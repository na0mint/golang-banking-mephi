package models

import (
	"errors"
	"time"
)

const (
	TxTypeTransfer       = "transfer"
	TxTypeDeposit        = "deposit"
	TxTypeWithdrawal     = "withdrawal"
	TxTypeCreditPayment  = "credit_payment"
	TxTypeCreditIssuance = "credit_issuance"
	TxTypePenalty        = "penalty"
)

type Transaction struct {
	ID            string    `json:"id"`
	FromAccountID *string   `json:"from_account_id,omitempty"`
	ToAccountID   *string   `json:"to_account_id,omitempty"`
	Amount        float64   `json:"amount"`
	Type          string    `json:"type"`
	Description   string    `json:"description"`
	CreatedAt     time.Time `json:"created_at"`
}

type TransferRequest struct {
	FromAccountID string  `json:"from_account_id"`
	ToAccountID   string  `json:"to_account_id"`
	Amount        float64 `json:"amount"`
}

func (r *TransferRequest) Validate() error {
	if r.FromAccountID == "" {
		return errors.New("поле from_account_id обязательно")
	}
	if r.ToAccountID == "" {
		return errors.New("поле to_account_id обязательно")
	}
	if r.FromAccountID == r.ToAccountID {
		return errors.New("нельзя переводить средства на тот же счёт")
	}
	if r.Amount <= 0 {
		return errors.New("сумма должна быть положительной")
	}
	return nil
}
