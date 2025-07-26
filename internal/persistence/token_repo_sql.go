package persistence

import (
    "database/sql"
    "time"
    "log"

    "gitlab.com/whodo-projects/saas/whodo-token/internal/domain/token"
    _ "github.com/go-sql-driver/mysql"
)

func NewDB(dsn string) *sql.DB {
    db, err := sql.Open("mysql", dsn)
    if err != nil {
        log.Fatalf("failed to open MySQL: %v", err)
    }
    db.SetConnMaxLifetime(time.Minute * 3)
    db.SetMaxOpenConns(10)
    db.SetMaxIdleConns(10)
    return db
}

type SqlTokenRepo struct {
    db *sql.DB
}

func NewSqlTokenRepo(db *sql.DB) token.TokenRepository {
    return &SqlTokenRepo{db: db}
}

func (r *SqlTokenRepo) Mint(to string, amount uint64) error {
    _, err := r.db.Exec(
        `INSERT INTO balances (user_id, balance) VALUES (?, ?)
         ON DUPLICATE KEY UPDATE balance = balance + ?`,
        to, amount, amount,
    )
    if err != nil {
        return err
    }
    _, err = r.db.Exec(
        `INSERT INTO transactions (user_id, from_user, to_user, amount, ts)
         VALUES (?, '', ?, ?, ?)`,
        to, to, amount, time.Now(),
    )
    return err
}

func (r *SqlTokenRepo) Transfer(from, to string, amount uint64) error {
    tx, err := r.db.Begin()
    if err != nil {
        return err
    }
    defer tx.Rollback()

    if _, err = tx.Exec(`UPDATE balances SET balance = balance - ? WHERE user_id = ?`, amount, from); err != nil {
        return err
    }
    if _, err = tx.Exec(
        `INSERT INTO balances (user_id, balance) VALUES (?, ?)
         ON DUPLICATE KEY UPDATE balance = balance + ?`,
        to, amount, amount,
    ); err != nil {
        return err
    }
    if _, err = tx.Exec(
        `INSERT INTO transactions (user_id, from_user, to_user, amount, ts)
         VALUES (?, ?, ?, ?, ?)`,
        from, from, to, amount, time.Now(),
    ); err != nil {
        return err
    }
    return tx.Commit()
}

func (r *SqlTokenRepo) BalanceOf(user string) (uint64, error) {
    var bal uint64
    err := r.db.QueryRow(`SELECT balance FROM balances WHERE user_id = ?`, user).Scan(&bal)
    if err == sql.ErrNoRows {
        return 0, nil
    }
    return bal, err
}

func (r *SqlTokenRepo) History(user string) ([]token.Tx, error) {
    rows, err := r.db.Query(
        `SELECT from_user, to_user, amount, ts FROM transactions WHERE user_id = ? ORDER BY ts DESC`,
        user,
    )
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var result []token.Tx
    for rows.Next() {
        var tx token.Tx
        if err := rows.Scan(&tx.From, &tx.To, &tx.Amount, &tx.Timestamp); err != nil {
            return nil, err
        }
        result = append(result, tx)
    }
    return result, nil
}
