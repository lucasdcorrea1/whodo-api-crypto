package token

import (
    "time"

    chain "gitlab.com/whodo-projects/saas/whodo-token/internal/blockchain"
    domain "gitlab.com/whodo-projects/saas/whodo-token/internal/domain/token"
)

// HistoryUseCase agora retorna []domain.Tx em vez de []chain.Transaction.
type HistoryUseCase struct {
    chain *chain.Blockchain
}

func NewHistoryUseCase(chain *chain.Blockchain) *HistoryUseCase {
    return &HistoryUseCase{chain: chain}
}

// Execute busca as txs on‑chain e as converte para domain.Tx
func (uc *HistoryUseCase) Execute(user string) ([]domain.Tx, error) {
    bcTxns := uc.chain.GetHistory(user)
    var out []domain.Tx
    for _, tx := range bcTxns {
        out = append(out, domain.Tx{
            Timestamp: time.Unix(tx.Timestamp, 0).UTC(),
            From:      tx.From,
            To:        tx.To,
            Amount:    tx.Amount,
        })
    }
    return out, nil
}
