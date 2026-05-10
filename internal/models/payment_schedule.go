package models

import "time"

const (
	PaymentStatusPending = "pending"
	PaymentStatusPaid    = "paid"
	PaymentStatusOverdue = "overdue"
)

type PaymentSchedule struct {
	ID          string     `json:"id"`
	CreditID    string     `json:"credit_id"`
	PaymentDate time.Time  `json:"payment_date"`
	Amount      float64    `json:"amount"`
	Status      string     `json:"status"`
	PaidAt      *time.Time `json:"paid_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
}
