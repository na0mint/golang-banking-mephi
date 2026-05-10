package service

import (
	"errors"
	"fmt"

	"github.com/sirupsen/logrus"
	"golang-banking-mephi/internal/models"
	"golang-banking-mephi/internal/repository"
)

type AccountService struct {
	accountRepo *repository.AccountRepository
	txRepo      *repository.TransactionRepository
	log         *logrus.Logger
}

func NewAccountService(
	accountRepo *repository.AccountRepository,
	txRepo *repository.TransactionRepository,
	log *logrus.Logger,
) *AccountService {
	return &AccountService{accountRepo: accountRepo, txRepo: txRepo, log: log}
}

func (s *AccountService) Create(userID string, req *models.CreateAccountRequest) (*models.Account, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	a := &models.Account{
		UserID:   userID,
		Currency: req.Currency,
	}
	if err := s.accountRepo.Create(a); err != nil {
		return nil, fmt.Errorf("создание счёта: %w", err)
	}
	s.log.WithFields(logrus.Fields{"account_id": a.ID, "user_id": userID}).Info("Счёт создан")
	return a, nil
}

func (s *AccountService) GetByID(id, userID string) (*models.Account, error) {
	a, err := s.accountRepo.GetByID(id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, errors.New("счёт не найден")
		}
		return nil, err
	}
	if a.UserID != userID {
		return nil, errors.New("доступ запрещён")
	}
	return a, nil
}

func (s *AccountService) GetUserAccounts(userID string) ([]*models.Account, error) {
	return s.accountRepo.GetByUserID(userID)
}

func (s *AccountService) Deposit(accountID, userID string, req *models.DepositRequest) (*models.Account, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}

	tx, err := s.accountRepo.BeginTx()
	if err != nil {
		return nil, fmt.Errorf("начало транзакции: %w", err)
	}
	defer tx.Rollback()

	a, err := s.accountRepo.GetByIDForUpdate(tx, accountID)
	if err != nil {
		return nil, errors.New("счёт не найден")
	}
	if a.UserID != userID {
		return nil, errors.New("доступ запрещён")
	}

	newBalance := a.Balance + req.Amount
	if err := s.accountRepo.UpdateBalance(tx, accountID, newBalance); err != nil {
		return nil, fmt.Errorf("обновление баланса: %w", err)
	}

	toID := accountID
	t := &models.Transaction{
		ToAccountID: &toID,
		Amount:      req.Amount,
		Type:        models.TxTypeDeposit,
		Description: "Пополнение баланса",
	}
	if err := s.txRepo.Create(tx, t); err != nil {
		return nil, fmt.Errorf("запись транзакции: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("подтверждение транзакции: %w", err)
	}

	a.Balance = newBalance
	s.log.WithFields(logrus.Fields{"account_id": accountID, "amount": req.Amount}).Info("Пополнение выполнено")
	return a, nil
}

func (s *AccountService) Withdraw(accountID, userID string, req *models.WithdrawRequest) (*models.Account, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}

	tx, err := s.accountRepo.BeginTx()
	if err != nil {
		return nil, fmt.Errorf("начало транзакции: %w", err)
	}
	defer tx.Rollback()

	a, err := s.accountRepo.GetByIDForUpdate(tx, accountID)
	if err != nil {
		return nil, errors.New("счёт не найден")
	}
	if a.UserID != userID {
		return nil, errors.New("доступ запрещён")
	}
	if a.Balance < req.Amount {
		return nil, repository.ErrInsufficientFunds
	}

	newBalance := a.Balance - req.Amount
	if err := s.accountRepo.UpdateBalance(tx, accountID, newBalance); err != nil {
		return nil, fmt.Errorf("обновление баланса: %w", err)
	}

	fromID := accountID
	t := &models.Transaction{
		FromAccountID: &fromID,
		Amount:        req.Amount,
		Type:          models.TxTypeWithdrawal,
		Description:   "Списание средств",
	}
	if err := s.txRepo.Create(tx, t); err != nil {
		return nil, fmt.Errorf("запись транзакции: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("подтверждение транзакции: %w", err)
	}

	a.Balance = newBalance
	return a, nil
}

func (s *AccountService) Transfer(userID string, req *models.TransferRequest) error {
	if err := req.Validate(); err != nil {
		return err
	}

	tx, err := s.accountRepo.BeginTx()
	if err != nil {
		return fmt.Errorf("начало транзакции: %w", err)
	}
	defer tx.Rollback()

	from, err := s.accountRepo.GetByIDForUpdate(tx, req.FromAccountID)
	if err != nil {
		return errors.New("счёт отправителя не найден")
	}
	if from.UserID != userID {
		return errors.New("доступ к счёту отправителя запрещён")
	}
	if from.Balance < req.Amount {
		return repository.ErrInsufficientFunds
	}

	to, err := s.accountRepo.GetByIDForUpdate(tx, req.ToAccountID)
	if err != nil {
		return errors.New("счёт получателя не найден")
	}

	if err := s.accountRepo.UpdateBalance(tx, from.ID, from.Balance-req.Amount); err != nil {
		return fmt.Errorf("списание со счёта: %w", err)
	}
	if err := s.accountRepo.UpdateBalance(tx, to.ID, to.Balance+req.Amount); err != nil {
		return fmt.Errorf("зачисление на счёт: %w", err)
	}

	fromID := req.FromAccountID
	toID := req.ToAccountID
	t := &models.Transaction{
		FromAccountID: &fromID,
		ToAccountID:   &toID,
		Amount:        req.Amount,
		Type:          models.TxTypeTransfer,
		Description:   "Перевод между счетами",
	}
	if err := s.txRepo.Create(tx, t); err != nil {
		return fmt.Errorf("запись транзакции: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("подтверждение транзакции: %w", err)
	}

	s.log.WithFields(logrus.Fields{
		"from": req.FromAccountID, "to": req.ToAccountID, "amount": req.Amount,
	}).Info("Перевод выполнен")
	return nil
}

func (s *AccountService) GetTransactions(accountID, userID string) ([]*models.Transaction, error) {
	a, err := s.accountRepo.GetByID(accountID)
	if err != nil {
		return nil, errors.New("счёт не найден")
	}
	if a.UserID != userID {
		return nil, errors.New("доступ запрещён")
	}
	return s.txRepo.GetByAccountID(accountID)
}
