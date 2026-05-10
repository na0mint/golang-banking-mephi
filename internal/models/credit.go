package models

import (
	"errors"
	"time"
)

const (
	CreditStatusActive  = "active"
	CreditStatusClosed  = "closed"
	CreditStatusOverdue = "overdue"
)

type Credit struct {
	ID             string    `json:"id"`
	UserID         string    `json:"user_id"`
	AccountID      string    `json:"account_id"`
	Amount         float64   `json:"amount"`
	InterestRate   float64   `json:"interest_rate"`
	TermMonths     int       `json:"term_months"`
	MonthlyPayment float64   `json:"monthly_payment"`
	RemainingDebt  float64   `json:"remaining_debt"`
	Status         string    `json:"status"`
	CreatedAt      time.Time `json:"created_at"`
}

type CreateCreditRequest struct {
	AccountID  string  `json:"account_id"`
	Amount     float64 `json:"amount"`
	TermMonths int     `json:"term_months"`
}

func (r *CreateCreditRequest) Validate() error {
	if r.AccountID == "" {
		return errors.New("поле account_id обязательно")
	}
	if r.Amount <= 0 {
		return errors.New("сумма должна быть положительной")
	}
	if r.Amount > 10_000_000 {
		return errors.New("сумма превышает максимальный лимит кредита")
	}
	if r.TermMonths < 1 || r.TermMonths > 360 {
		return errors.New("срок кредита должен быть от 1 до 360 месяцев")
	}
	return nil
}
