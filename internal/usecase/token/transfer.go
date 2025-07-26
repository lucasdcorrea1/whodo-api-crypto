// internal/usecase/token/transfer.go
package token

import (
    "fmt"
    "time"

    "gitlab.com/whodo-projects/saas/whodo-token/internal/blockchain"
    "gitlab.com/whodo-projects/saas/whodo-token/internal/persistence"
)

type TransferUseCase struct {
    chain     *blockchain.Blockchain
    blockRepo *persistence.BlockRepo
}

func NewTransferUseCase(chain *blockchain.Blockchain, repo *persistence.BlockRepo) *TransferUseCase {
    return &TransferUseCase{chain: chain, blockRepo: repo}
}

func (uc *TransferUseCase) Execute(from, to string, amount uint64) error {
    // 1) tenta adicionar na mempool (valida saldo internamente)
    if err := uc.chain.AddToMempool(blockchain.Transaction{
        From:      from,
        To:        to,
        Amount:    amount,
        Timestamp: time.Now().Unix(),
    }); err != nil {
        return err  // já contém mensagem de "saldo insuficiente" se for o caso
    }

    // 2) mina o bloco com as transações validadas
    blk := uc.chain.MinePendingTransactions(from)

    // 3) persiste o bloco e as transações
    if _, err := uc.blockRepo.SaveBlock(blk); err != nil {
        return fmt.Errorf("falha ao salvar bloco: %w", err)
    }
    return nil
}
