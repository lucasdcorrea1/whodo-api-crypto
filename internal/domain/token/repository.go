package token

type TokenRepository interface {
    Mint(to string, amount uint64) error
    Transfer(from, to string, amount uint64) error
    BalanceOf(user string) (uint64, error)
    History(user string) ([]Tx, error)
}
