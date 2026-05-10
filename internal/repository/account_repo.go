package repository

import (
	"database/sql"
	"errors"
	"fmt"

	"golang-banking-mephi/internal/models"
)

type AccountRepository struct {
	db *sql.DB
}

func NewAccountRepository(db *sql.DB) *AccountRepository {
	return &AccountRepository{db: db}
}

func (r *AccountRepository) Create(a *models.Account) error {
	query := `
		INSERT INTO accounts (user_id, currency)
		VALUES ($1, $2)
		RETURNING id, balance, created_at`
	return r.db.QueryRow(query, a.UserID, a.Currency).
		Scan(&a.ID, &a.Balance, &a.CreatedAt)
}

func (r *AccountRepository) GetByID(id string) (*models.Account, error) {
	a := &models.Account{}
	query := `SELECT id, user_id, balance, currency, created_at FROM accounts WHERE id = $1`
	err := r.db.QueryRow(query, id).
		Scan(&a.ID, &a.UserID, &a.Balance, &a.Currency, &a.CreatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("получение счёта: %w", err)
	}
	return a, nil
}

func (r *AccountRepository) GetByIDForUpdate(tx *sql.Tx, id string) (*models.Account, error) {
	a := &models.Account{}
	query := `SELECT id, user_id, balance, currency, created_at FROM accounts WHERE id = $1 FOR UPDATE`
	err := tx.QueryRow(query, id).
		Scan(&a.ID, &a.UserID, &a.Balance, &a.Currency, &a.CreatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("блокировка счёта для обновления: %w", err)
	}
	return a, nil
}

func (r *AccountRepository) GetByUserID(userID string) ([]*models.Account, error) {
	query := `SELECT id, user_id, balance, currency, created_at FROM accounts WHERE user_id = $1 ORDER BY created_at`
	rows, err := r.db.Query(query, userID)
	if err != nil {
		return nil, fmt.Errorf("список счётов: %w", err)
	}
	defer rows.Close()

	var accounts []*models.Account
	for rows.Next() {
		a := &models.Account{}
		if err := rows.Scan(&a.ID, &a.UserID, &a.Balance, &a.Currency, &a.CreatedAt); err != nil {
			return nil, err
		}
		accounts = append(accounts, a)
	}
	return accounts, rows.Err()
}

func (r *AccountRepository) UpdateBalance(tx *sql.Tx, id string, newBalance float64) error {
	var err error
	query := `UPDATE accounts SET balance = $1 WHERE id = $2`
	if tx != nil {
		_, err = tx.Exec(query, newBalance, id)
	} else {
		_, err = r.db.Exec(query, newBalance, id)
	}
	return err
}

func (r *AccountRepository) BeginTx() (*sql.Tx, error) {
	return r.db.Begin()
}
