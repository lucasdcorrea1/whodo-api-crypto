package persistence

import (
    "database/sql"
    "log"

    "github.com/google/uuid"
    "gitlab.com/whodo-projects/saas/whodo-token/internal/blockchain"
)

type BlockRepo struct {
    db *sql.DB
}

func NewBlockRepo(db *sql.DB) *BlockRepo {
    return &BlockRepo{db: db}
}

// SaveBlock persiste um bloco e suas transações no MySQL.
func (r *BlockRepo) SaveBlock(b *blockchain.Block) (string, error) {
    blockID := uuid.New().String()

    // insere o bloco
    _, err := r.db.Exec(`
        INSERT INTO blocks (id, block_index, timestamp, prev_hash, hash, nonce)
        VALUES (?, ?, ?, ?, ?, ?)`,
        blockID, b.Index, b.Timestamp, b.PrevHash, b.Hash, b.Nonce,
    )
    if err != nil {
        return "", err
    }

    // insere cada transação
    for _, tx := range b.Transactions {
        txID := uuid.New().String()
        if _, err := r.db.Exec(`
            INSERT INTO transactions (id, block_id, `+"`from`"+`, `+"`to`"+`, amount, timestamp)
            VALUES (?, ?, ?, ?, ?, ?)`,
            txID, blockID, tx.From, tx.To, tx.Amount, tx.Timestamp,
        ); err != nil {
            return "", err
        }
    }

    return blockID, nil
}

// GetBalanceFromDB calcula o saldo somando créditos e débitos de todas as transações.
func (r *BlockRepo) GetBalanceFromDB(userID string) (uint64, error) {
    var bal sql.NullInt64
    err := r.db.QueryRow(`
        SELECT
          COALESCE(
            SUM(CASE WHEN `+"`to`"+`   = ? THEN amount ELSE 0 END) -
            SUM(CASE WHEN `+"`from`"+` = ? THEN amount ELSE 0 END),
            0
          ) AS balance
        FROM transactions
    `, userID, userID).Scan(&bal)
    if err != nil {
        return 0, err
    }
    return uint64(bal.Int64), nil
}

// LoadBlockchain carrega todos os blocos e transações do banco para a cadeia em memória.
func (r *BlockRepo) LoadBlockchain(difficulty int) (*blockchain.Blockchain, error) {
    rows, err := r.db.Query(`
        SELECT id, block_index, timestamp, prev_hash, hash, nonce
          FROM blocks
         ORDER BY block_index`)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var blocks []*blockchain.Block
    for rows.Next() {
        var (
            id       string
            idx      uint64
            ts       int64
            prevHash string
            hash     string
            nonce    uint64
        )
        if err := rows.Scan(&id, &idx, &ts, &prevHash, &hash, &nonce); err != nil {
            return nil, err
        }

        txRows, err := r.db.Query(`
            SELECT `+"`from`"+`, `+"`to`"+`, amount, timestamp
              FROM transactions
             WHERE block_id = ?
             ORDER BY timestamp`, id)
        if err != nil {
            return nil, err
        }

        var txs []blockchain.Transaction
        for txRows.Next() {
            var tx blockchain.Transaction
            if err := txRows.Scan(&tx.From, &tx.To, &tx.Amount, &tx.Timestamp); err != nil {
                txRows.Close()
                return nil, err
            }
            txs = append(txs, tx)
        }
        txRows.Close()

        blk := &blockchain.Block{
            Index:        idx,
            Timestamp:    ts,
            Transactions: txs,
            PrevHash:     prevHash,
            Hash:         hash,
            Nonce:        nonce,
        }
        blocks = append(blocks, blk)
    }

    bc := blockchain.NewBlockchain(difficulty)
    if len(blocks) > 0 {
        bc.ReplaceChain(blocks)
        log.Printf("Loaded %d blocks from DB", len(blocks))
    }
    return bc, nil
}
