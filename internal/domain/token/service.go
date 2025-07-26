package token

import "errors"

var ErrInsufficientBalance = errors.New("insufficient balance")

type Service struct {
    repo TokenRepository
}

func NewService(r TokenRepository) *Service {
    return &Service{repo: r}
}

func (s *Service) Mint(to string, amount uint64) error {
    return s.repo.Mint(to, amount)
}

func (s *Service) Transfer(from, to string, amount uint64) error {
    bal, err := s.repo.BalanceOf(from)
    if err != nil {
        return err
    }
    if bal < amount {
        return ErrInsufficientBalance
    }
    return s.repo.Transfer(from, to, amount)
}

func (s *Service) BalanceOf(user string) (uint64, error) {
    return s.repo.BalanceOf(user)
}

func (s *Service) History(user string) ([]Tx, error) {
    return s.repo.History(user)
}
