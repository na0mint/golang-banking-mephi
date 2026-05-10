package repository

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"golang-banking-mephi/internal/models"
)

type PaymentScheduleRepository struct {
	db *sql.DB
}

func NewPaymentScheduleRepository(db *sql.DB) *PaymentScheduleRepository {
	return &PaymentScheduleRepository{db: db}
}

func (r *PaymentScheduleRepository) CreateBatch(tx *sql.Tx, schedules []*models.PaymentSchedule) error {
	query := `
		INSERT INTO payment_schedules (credit_id, payment_date, amount, status)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at`
	for _, s := range schedules {
		if err := tx.QueryRow(query, s.CreditID, s.PaymentDate, s.Amount, s.Status).
			Scan(&s.ID, &s.CreatedAt); err != nil {
			return fmt.Errorf("создание графика платежей: %w", err)
		}
	}
	return nil
}

func (r *PaymentScheduleRepository) GetByCreditID(creditID string) ([]*models.PaymentSchedule, error) {
	query := `
		SELECT id, credit_id, payment_date, amount, status, paid_at, created_at
		FROM payment_schedules WHERE credit_id = $1 ORDER BY payment_date`
	rows, err := r.db.Query(query, creditID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanSchedules(rows)
}

func (r *PaymentScheduleRepository) GetOverdue(now time.Time) ([]*models.PaymentSchedule, error) {
	query := `
		SELECT id, credit_id, payment_date, amount, status, paid_at, created_at
		FROM payment_schedules
		WHERE status = 'pending' AND payment_date < $1
		ORDER BY payment_date`
	rows, err := r.db.Query(query, now)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanSchedules(rows)
}

func (r *PaymentScheduleRepository) GetPendingUpTo(creditID string, until time.Time) ([]*models.PaymentSchedule, error) {
	query := `
		SELECT id, credit_id, payment_date, amount, status, paid_at, created_at
		FROM payment_schedules
		WHERE credit_id = $1 AND status = 'pending' AND payment_date <= $2
		ORDER BY payment_date`
	rows, err := r.db.Query(query, creditID, until)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanSchedules(rows)
}

func (r *PaymentScheduleRepository) GetByID(id string) (*models.PaymentSchedule, error) {
	s := &models.PaymentSchedule{}
	query := `SELECT id, credit_id, payment_date, amount, status, paid_at, created_at FROM payment_schedules WHERE id = $1`
	err := r.db.QueryRow(query, id).Scan(&s.ID, &s.CreditID, &s.PaymentDate, &s.Amount, &s.Status, &s.PaidAt, &s.CreatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return s, nil
}

func (r *PaymentScheduleRepository) MarkPaid(tx *sql.Tx, id string, paidAt time.Time) error {
	_, err := tx.Exec(
		`UPDATE payment_schedules SET status = 'paid', paid_at = $1 WHERE id = $2`,
		paidAt, id,
	)
	return err
}

func (r *PaymentScheduleRepository) MarkOverdue(tx *sql.Tx, id string) error {
	_, err := tx.Exec(`UPDATE payment_schedules SET status = 'overdue' WHERE id = $1`, id)
	return err
}

func (r *PaymentScheduleRepository) UpdateAmount(tx *sql.Tx, id string, amount float64) error {
	_, err := tx.Exec(`UPDATE payment_schedules SET amount = $1 WHERE id = $2`, amount, id)
	return err
}

func scanSchedules(rows *sql.Rows) ([]*models.PaymentSchedule, error) {
	var schedules []*models.PaymentSchedule
	for rows.Next() {
		s := &models.PaymentSchedule{}
		if err := rows.Scan(&s.ID, &s.CreditID, &s.PaymentDate, &s.Amount, &s.Status, &s.PaidAt, &s.CreatedAt); err != nil {
			return nil, err
		}
		schedules = append(schedules, s)
	}
	return schedules, rows.Err()
}
