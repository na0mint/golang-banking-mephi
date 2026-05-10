package repository

import (
	"database/sql"
	"fmt"
	"time"

	"golang-banking-mephi/internal/models"
)

type TransactionRepository struct {
	db *sql.DB
}

func NewTransactionRepository(db *sql.DB) *TransactionRepository {
	return &TransactionRepository{db: db}
}

func (r *TransactionRepository) Create(tx *sql.Tx, t *models.Transaction) error {
	query := `
		INSERT INTO transactions (from_account_id, to_account_id, amount, type, description)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at`
	var err error
	if tx != nil {
		err = tx.QueryRow(query, t.FromAccountID, t.ToAccountID, t.Amount, t.Type, t.Description).
			Scan(&t.ID, &t.CreatedAt)
	} else {
		err = r.db.QueryRow(query, t.FromAccountID, t.ToAccountID, t.Amount, t.Type, t.Description).
			Scan(&t.ID, &t.CreatedAt)
	}
	return err
}

func (r *TransactionRepository) GetByAccountID(accountID string) ([]*models.Transaction, error) {
	query := `
		SELECT id, from_account_id, to_account_id, amount, type, description, created_at
		FROM transactions
		WHERE from_account_id = $1 OR to_account_id = $1
		ORDER BY created_at DESC`
	rows, err := r.db.Query(query, accountID)
	if err != nil {
		return nil, fmt.Errorf("список транзакций: %w", err)
	}
	defer rows.Close()

	return scanTransactions(rows)
}

func (r *TransactionRepository) GetByAccountIDAndPeriod(accountID string, from, to time.Time) ([]*models.Transaction, error) {
	query := `
		SELECT id, from_account_id, to_account_id, amount, type, description, created_at
		FROM transactions
		WHERE (from_account_id = $1 OR to_account_id = $1)
		  AND created_at >= $2 AND created_at < $3
		ORDER BY created_at DESC`
	rows, err := r.db.Query(query, accountID, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanTransactions(rows)
}

func scanTransactions(rows *sql.Rows) ([]*models.Transaction, error) {
	var txs []*models.Transaction
	for rows.Next() {
		t := &models.Transaction{}
		if err := rows.Scan(
			&t.ID, &t.FromAccountID, &t.ToAccountID,
			&t.Amount, &t.Type, &t.Description, &t.CreatedAt,
		); err != nil {
			return nil, err
		}
		txs = append(txs, t)
	}
	return txs, rows.Err()
}
