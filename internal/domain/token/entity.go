package token

import "time"

type Tx struct {
    Timestamp time.Time `json:"timestamp"`
    From      string    `json:"from"`
    To        string    `json:"to"`
    Amount    uint64    `json:"amount"`
}

type BalanceResponse struct {
    Balance uint64 `json:"balance"`
}
