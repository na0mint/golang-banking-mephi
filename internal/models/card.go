package models

import (
	"errors"
	"time"
)

type Card struct {
	ID                  string    `json:"id"`
	AccountID           string    `json:"account_id"`
	UserID              string    `json:"user_id"`
	CardNumberEncrypted string    `json:"-"`
	CardNumberHMAC      string    `json:"-"`
	ExpiryEncrypted     string    `json:"-"`
	CVVHash             string    `json:"-"`
	CreatedAt           time.Time `json:"created_at"`

	// populated on read for owner
	CardNumber string `json:"card_number,omitempty"`
	Expiry     string `json:"expiry,omitempty"`
}

type CardResponse struct {
	ID         string    `json:"id"`
	AccountID  string    `json:"account_id"`
	CardNumber string    `json:"card_number"`
	Expiry     string    `json:"expiry"`
	CreatedAt  time.Time `json:"created_at"`
}

type IssueCardRequest struct {
	AccountID string `json:"account_id"`
}

func (r *IssueCardRequest) Validate() error {
	if r.AccountID == "" {
		return errors.New("поле account_id обязательно")
	}
	return nil
}
