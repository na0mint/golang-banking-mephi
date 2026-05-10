package repository

import (
	"database/sql"
	"errors"
	"fmt"

	"golang-banking-mephi/internal/models"
)

type CreditRepository struct {
	db *sql.DB
}

func NewCreditRepository(db *sql.DB) *CreditRepository {
	return &CreditRepository{db: db}
}

func (r *CreditRepository) Create(tx *sql.Tx, c *models.Credit) error {
	query := `
		INSERT INTO credits (user_id, account_id, amount, interest_rate, term_months, monthly_payment, remaining_debt, status)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, created_at`
	return tx.QueryRow(query,
		c.UserID, c.AccountID, c.Amount, c.InterestRate,
		c.TermMonths, c.MonthlyPayment, c.RemainingDebt, c.Status,
	).Scan(&c.ID, &c.CreatedAt)
}

func (r *CreditRepository) GetByID(id string) (*models.Credit, error) {
	c := &models.Credit{}
	query := `
		SELECT id, user_id, account_id, amount, interest_rate, term_months, monthly_payment, remaining_debt, status, created_at
		FROM credits WHERE id = $1`
	err := r.db.QueryRow(query, id).Scan(
		&c.ID, &c.UserID, &c.AccountID, &c.Amount, &c.InterestRate,
		&c.TermMonths, &c.MonthlyPayment, &c.RemainingDebt, &c.Status, &c.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("получение кредита: %w", err)
	}
	return c, nil
}

func (r *CreditRepository) GetByUserID(userID string) ([]*models.Credit, error) {
	query := `
		SELECT id, user_id, account_id, amount, interest_rate, term_months, monthly_payment, remaining_debt, status, created_at
		FROM credits WHERE user_id = $1 ORDER BY created_at DESC`
	rows, err := r.db.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var credits []*models.Credit
	for rows.Next() {
		c := &models.Credit{}
		if err := rows.Scan(
			&c.ID, &c.UserID, &c.AccountID, &c.Amount, &c.InterestRate,
			&c.TermMonths, &c.MonthlyPayment, &c.RemainingDebt, &c.Status, &c.CreatedAt,
		); err != nil {
			return nil, err
		}
		credits = append(credits, c)
	}
	return credits, rows.Err()
}

func (r *CreditRepository) UpdateStatus(id, status string) error {
	_, err := r.db.Exec(`UPDATE credits SET status = $1 WHERE id = $2`, status, id)
	return err
}

func (r *CreditRepository) UpdateRemainingDebt(tx *sql.Tx, id string, remaining float64) error {
	_, err := tx.Exec(`UPDATE credits SET remaining_debt = $1 WHERE id = $2`, remaining, id)
	return err
}

func (r *CreditRepository) GetActiveCredits() ([]*models.Credit, error) {
	query := `
		SELECT id, user_id, account_id, amount, interest_rate, term_months, monthly_payment, remaining_debt, status, created_at
		FROM credits WHERE status = 'active' OR status = 'overdue'`
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var credits []*models.Credit
	for rows.Next() {
		c := &models.Credit{}
		if err := rows.Scan(
			&c.ID, &c.UserID, &c.AccountID, &c.Amount, &c.InterestRate,
			&c.TermMonths, &c.MonthlyPayment, &c.RemainingDebt, &c.Status, &c.CreatedAt,
		); err != nil {
			return nil, err
		}
		credits = append(credits, c)
	}
	return credits, rows.Err()
}

func (r *CreditRepository) BeginTx() (*sql.Tx, error) {
	return r.db.Begin()
}
