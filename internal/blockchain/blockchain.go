package blockchain

import (
    "crypto/sha256"
    "encoding/hex"
    "errors"
    "fmt"
    "strings"
    "sync"
    "time"
)

type Transaction struct {
    From      string
    To        string
    Amount    uint64
    Timestamp int64

    // NOVOS CAMPOS:
    Nonce     uint64 // para evitar replay
    Signature string // assinatura digital do payload
}

type Block struct {
    Index        uint64
    Timestamp    int64
    Transactions []Transaction
    PrevHash     string
    Hash         string
    Nonce        uint64
}

type Blockchain struct {
    mu         sync.Mutex
    difficulty int
    blocks     []*Block
    mempool    []Transaction

    // NOVO: mapa de nonces por usuário
    nonces map[string]uint64
}

func NewBlockchain(difficulty int) *Blockchain {
    genesis := &Block{
        Index:        1,
        Timestamp:    time.Now().Unix(),
        Transactions: nil,
        PrevHash:     "0",
    }
    genesis.Hash = calculateHash(*genesis)
    return &Blockchain{
        difficulty: difficulty,
        blocks:     []*Block{genesis},
        mempool:    make([]Transaction, 0),
        nonces:     make(map[string]uint64),
    }
}

func calculateHash(b Block) string {
    record := fmt.Sprintf("%d%d%v%s%d", b.Index, b.Timestamp, b.Transactions, b.PrevHash, b.Nonce)
    h := sha256.Sum256([]byte(record))
    return hex.EncodeToString(h[:])
}

// ValidateTransaction agora faz 3 checagens:
// 1) saldo (como antes)
// 2) nonce esperado (evita replay / duplicação)
// 3) formato e assinatura (placeholder)
func (bc *Blockchain) ValidateTransaction(tx Transaction) error {
    // 1) Verifica saldo, exceto mint
    if tx.From != "" {
        bal := bc.GetBalance(tx.From)
        if bal < tx.Amount {
            return fmt.Errorf("saldo insuficiente: %d disponível, tentou %d", bal, tx.Amount)
        }
    }

    // 2) Nonce: cada tx deve vir em ordem incremental
    expected := bc.nonces[tx.From] + 1
    if tx.From != "" && tx.Nonce != expected {
        return fmt.Errorf("nonce inválido: esperado %d, recebeu %d", expected, tx.Nonce)
    }

    // 3) Assinatura: placeholder para verificar assinatura ECDSA etc.
    if tx.From != "" {
        if tx.Signature == "" {
            return errors.New("assinatura ausente")
        }
        // se você implementar, chame verifySignature(tx)
        // if !verifySignature(tx) {
        //     return errors.New("assinatura inválida")
        // }
    }

    return nil
}

// AddToMempool adiciona tx válida ao pool, e avança o nonce
func (bc *Blockchain) AddToMempool(tx Transaction) error {
    bc.mu.Lock()
    defer bc.mu.Unlock()

    if err := bc.ValidateTransaction(tx); err != nil {
        return err
    }
    // se passou, registra novo nonce
    if tx.From != "" {
        bc.nonces[tx.From] = tx.Nonce
    }
    bc.mempool = append(bc.mempool, tx)
    return nil
}

// MinePendingTransactions consome mempool e minera o bloco
func (bc *Blockchain) MinePendingTransactions(miner string) *Block {
    bc.mu.Lock()
    defer bc.mu.Unlock()

    pending := bc.mempool
    bc.mempool = nil

    prev := bc.blocks[len(bc.blocks)-1]
    newBlock := &Block{
        Index:        prev.Index + 1,
        Timestamp:    time.Now().Unix(),
        Transactions: pending,
        PrevHash:     prev.Hash,
    }

    // proof‑of‑work
    for {
        newBlock.Hash = calculateHash(*newBlock)
        if strings.HasPrefix(newBlock.Hash, strings.Repeat("0", bc.difficulty)) {
            break
        }
        newBlock.Nonce++
    }

    bc.blocks = append(bc.blocks, newBlock)
    return newBlock
}

// GetBalance soma créditos e débitos na chain em memória.
func (bc *Blockchain) GetBalance(user string) uint64 {
    var balance uint64
    for _, block := range bc.blocks {
        for _, tx := range block.Transactions {
            if tx.To == user {
                balance += tx.Amount
            }
            if tx.From == user {
                balance -= tx.Amount
            }
        }
    }
    return balance
}

// GetHistory retorna todas txns on‑chain envolvendo o usuário.
func (bc *Blockchain) GetHistory(user string) []Transaction {
    var history []Transaction
    for _, block := range bc.blocks {
        for _, tx := range block.Transactions {
            if tx.To == user || tx.From == user {
                history = append(history, tx)
            }
        }
    }
    return history
}

func (bc *Blockchain) ReplaceChain(newBlocks []*Block) {
    bc.mu.Lock()
    defer bc.mu.Unlock()
    bc.blocks = newBlocks
}