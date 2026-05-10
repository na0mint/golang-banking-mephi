package service

import (
	"errors"
	"fmt"

	"github.com/sirupsen/logrus"
	"golang-banking-mephi/internal/models"
	"golang-banking-mephi/internal/repository"
)

type CardService struct {
	cardRepo    *repository.CardRepository
	accountRepo *repository.AccountRepository
	pgpPass     string
	hmacSecret  string
	log         *logrus.Logger
}

func NewCardService(
	cardRepo *repository.CardRepository,
	accountRepo *repository.AccountRepository,
	pgpPass, hmacSecret string,
	log *logrus.Logger,
) *CardService {
	return &CardService{
		cardRepo:    cardRepo,
		accountRepo: accountRepo,
		pgpPass:     pgpPass,
		hmacSecret:  hmacSecret,
		log:         log,
	}
}

func (s *CardService) IssueCard(userID string, req *models.IssueCardRequest) (*models.CardResponse, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}

	account, err := s.accountRepo.GetByID(req.AccountID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, errors.New("счёт не найден")
		}
		return nil, err
	}
	if account.UserID != userID {
		return nil, errors.New("доступ запрещён")
	}

	cardNumber := GenerateCardNumber()
	expiry := GenerateExpiry()
	cvv := GenerateCVV()

	encNumber, err := PGPEncrypt(cardNumber, s.pgpPass)
	if err != nil {
		return nil, fmt.Errorf("шифрование номера карты: %w", err)
	}
	encExpiry, err := PGPEncrypt(expiry, s.pgpPass)
	if err != nil {
		return nil, fmt.Errorf("шифрование срока действия: %w", err)
	}
	cvvHash, err := HashCVV(cvv)
	if err != nil {
		return nil, fmt.Errorf("хеширование CVV: %w", err)
	}
	numberHMAC := ComputeHMAC(cardNumber, s.hmacSecret)

	card := &models.Card{
		AccountID:           req.AccountID,
		UserID:              userID,
		CardNumberEncrypted: encNumber,
		CardNumberHMAC:      numberHMAC,
		ExpiryEncrypted:     encExpiry,
		CVVHash:             cvvHash,
	}
	if err := s.cardRepo.Create(card); err != nil {
		return nil, fmt.Errorf("сохранение карты: %w", err)
	}

	s.log.WithFields(logrus.Fields{
		"card_id": card.ID, "account_id": req.AccountID,
	}).Info("Карта выпущена")

	return &models.CardResponse{
		ID:         card.ID,
		AccountID:  card.AccountID,
		CardNumber: cardNumber,
		Expiry:     expiry,
		CreatedAt:  card.CreatedAt,
	}, nil
}

func (s *CardService) GetUserCards(userID string) ([]*models.CardResponse, error) {
	cards, err := s.cardRepo.GetByUserID(userID)
	if err != nil {
		return nil, err
	}

	result := make([]*models.CardResponse, 0, len(cards))
	for _, c := range cards {
		resp, err := s.decryptCard(c)
		if err != nil {
			s.log.WithError(err).WithField("card_id", c.ID).Warn("Ошибка дешифрования карты")
			continue
		}
		result = append(result, resp)
	}
	return result, nil
}

func (s *CardService) GetCardByID(cardID, userID string) (*models.CardResponse, error) {
	card, err := s.cardRepo.GetByID(cardID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, errors.New("карта не найдена")
		}
		return nil, err
	}
	if card.UserID != userID {
		return nil, errors.New("доступ запрещён")
	}

	return s.decryptCard(card)
}

func (s *CardService) decryptCard(c *models.Card) (*models.CardResponse, error) {
	cardNumber, err := PGPDecrypt(c.CardNumberEncrypted, s.pgpPass)
	if err != nil {
		return nil, fmt.Errorf("дешифрование номера: %w", err)
	}
	if !VerifyHMAC(cardNumber, s.hmacSecret, c.CardNumberHMAC) {
		return nil, errors.New("проверка целостности карты не пройдена")
	}
	expiry, err := PGPDecrypt(c.ExpiryEncrypted, s.pgpPass)
	if err != nil {
		return nil, fmt.Errorf("дешифрование срока действия: %w", err)
	}
	return &models.CardResponse{
		ID:         c.ID,
		AccountID:  c.AccountID,
		CardNumber: cardNumber,
		Expiry:     expiry,
		CreatedAt:  c.CreatedAt,
	}, nil
}
