package repository

import (
	"database/sql"
	"errors"
	"fmt"

	"golang-banking-mephi/internal/models"
)

type CardRepository struct {
	db *sql.DB
}

func NewCardRepository(db *sql.DB) *CardRepository {
	return &CardRepository{db: db}
}

func (r *CardRepository) Create(c *models.Card) error {
	query := `
		INSERT INTO cards (account_id, user_id, card_number_encrypted, card_number_hmac, expiry_encrypted, cvv_hash)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, created_at`
	return r.db.QueryRow(query,
		c.AccountID, c.UserID,
		c.CardNumberEncrypted, c.CardNumberHMAC,
		c.ExpiryEncrypted, c.CVVHash,
	).Scan(&c.ID, &c.CreatedAt)
}

func (r *CardRepository) GetByID(id string) (*models.Card, error) {
	c := &models.Card{}
	query := `
		SELECT id, account_id, user_id, card_number_encrypted, card_number_hmac, expiry_encrypted, cvv_hash, created_at
		FROM cards WHERE id = $1`
	err := r.db.QueryRow(query, id).Scan(
		&c.ID, &c.AccountID, &c.UserID,
		&c.CardNumberEncrypted, &c.CardNumberHMAC,
		&c.ExpiryEncrypted, &c.CVVHash, &c.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("получение карты: %w", err)
	}
	return c, nil
}

func (r *CardRepository) GetByUserID(userID string) ([]*models.Card, error) {
	query := `
		SELECT id, account_id, user_id, card_number_encrypted, card_number_hmac, expiry_encrypted, cvv_hash, created_at
		FROM cards WHERE user_id = $1 ORDER BY created_at`
	rows, err := r.db.Query(query, userID)
	if err != nil {
		return nil, fmt.Errorf("список карт: %w", err)
	}
	defer rows.Close()

	var cards []*models.Card
	for rows.Next() {
		c := &models.Card{}
		if err := rows.Scan(
			&c.ID, &c.AccountID, &c.UserID,
			&c.CardNumberEncrypted, &c.CardNumberHMAC,
			&c.ExpiryEncrypted, &c.CVVHash, &c.CreatedAt,
		); err != nil {
			return nil, err
		}
		cards = append(cards, c)
	}
	return cards, rows.Err()
}

func (r *CardRepository) GetByAccountID(accountID string) ([]*models.Card, error) {
	query := `
		SELECT id, account_id, user_id, card_number_encrypted, card_number_hmac, expiry_encrypted, cvv_hash, created_at
		FROM cards WHERE account_id = $1`
	rows, err := r.db.Query(query, accountID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var cards []*models.Card
	for rows.Next() {
		c := &models.Card{}
		if err := rows.Scan(
			&c.ID, &c.AccountID, &c.UserID,
			&c.CardNumberEncrypted, &c.CardNumberHMAC,
			&c.ExpiryEncrypted, &c.CVVHash, &c.CreatedAt,
		); err != nil {
			return nil, err
		}
		cards = append(cards, c)
	}
	return cards, rows.Err()
}
