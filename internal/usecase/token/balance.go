package token

import "gitlab.com/whodo-projects/saas/whodo-token/internal/blockchain"

// BalanceUseCase volta a usar *somente* a chain em memória
type BalanceUseCase struct {
    chain *blockchain.Blockchain
}

func NewBalanceUseCase(chain *blockchain.Blockchain) *BalanceUseCase {
    return &BalanceUseCase{chain: chain}
}

func (uc *BalanceUseCase) Execute(user string) (uint64, error) {
    return uc.chain.GetBalance(user), nil
}
