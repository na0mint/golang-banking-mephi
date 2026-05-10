package models

import (
	"errors"
	"time"
)

type Account struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	Balance   float64   `json:"balance"`
	Currency  string    `json:"currency"`
	CreatedAt time.Time `json:"created_at"`
}

type CreateAccountRequest struct {
	Currency string `json:"currency"`
}

type DepositRequest struct {
	Amount float64 `json:"amount"`
}

type WithdrawRequest struct {
	Amount float64 `json:"amount"`
}

func (r *CreateAccountRequest) Validate() error {
	if r.Currency == "" {
		r.Currency = "RUB"
	}
	if r.Currency != "RUB" {
		return errors.New("поддерживается только валюта RUB")
	}
	return nil
}

func (r *DepositRequest) Validate() error {
	if r.Amount <= 0 {
		return errors.New("сумма должна быть положительной")
	}
	if r.Amount > 10_000_000 {
		return errors.New("сумма превышает максимально допустимое значение")
	}
	return nil
}

func (r *WithdrawRequest) Validate() error {
	if r.Amount <= 0 {
		return errors.New("сумма должна быть положительной")
	}
	return nil
}
