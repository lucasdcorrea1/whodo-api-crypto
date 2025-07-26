// internal/usecase/token/mint.go
package token

import (
    "time"

    "gitlab.com/whodo-projects/saas/whodo-token/internal/blockchain"
    "gitlab.com/whodo-projects/saas/whodo-token/internal/persistence"
)

type MintUseCase struct {
    chain     *blockchain.Blockchain
    blockRepo *persistence.BlockRepo
}

func NewMintUseCase(chain *blockchain.Blockchain, repo *persistence.BlockRepo) *MintUseCase {
    return &MintUseCase{chain: chain, blockRepo: repo}
}

func (uc *MintUseCase) Execute(user string, amount uint64) error {
    // 1) adiciona a transação na mempool (já faz validação interna)
    if err := uc.chain.AddToMempool(blockchain.Transaction{
        From:      "",
        To:        user,
        Amount:    amount,
        Timestamp: time.Now().Unix(),
    }); err != nil {
        return err
    }

    // 2) mina o bloco com tudo que está na mempool
    blk := uc.chain.MinePendingTransactions(user)

    // 3) persiste no banco
    _, err := uc.blockRepo.SaveBlock(blk)
    return err
}
