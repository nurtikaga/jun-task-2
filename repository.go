package wallet

import (
	"database/sql"
	"fmt"

	_ "github.com/lib/pq"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Get(id WalletID) (*Wallet, bool) {
	row := r.db.QueryRow(
		`SELECT id, owner_id, balance, status FROM wallets WHERE id = $1`, string(id),
	)
	var w Wallet
	var status string
	err := row.Scan(&w.id, &w.ownerID, &w.balance, &status)
	if err == sql.ErrNoRows {
		return nil, false
	}
	if err != nil {
		return nil, false
	}
	w.status = Status(status)
	return &w, true
}

func (r *Repository) Save(w *Wallet) error {
	_, err := r.db.Exec(
		`INSERT INTO wallets (id, owner_id, balance, status)
		 VALUES ($1, $2, $3, $4)
		 ON CONFLICT (id) DO UPDATE
		   SET balance = EXCLUDED.balance,
		       status  = EXCLUDED.status`,
		string(w.id), string(w.ownerID), w.balance, string(w.status),
	)
	if err != nil {
		return fmt.Errorf("save wallet: %w", err)
	}
	return nil
}

func (r *Repository) Exists(id WalletID) bool {
	var exists bool
	_ = r.db.QueryRow(
		`SELECT EXISTS(SELECT 1 FROM wallets WHERE id = $1)`, string(id),
	).Scan(&exists)
	return exists
}
