package service

import (
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/sirupsen/logrus"
	"golang-banking-mephi/internal/models"
	"golang-banking-mephi/internal/repository"
)

type CreditService struct {
	creditRepo  *repository.CreditRepository
	schedRepo   *repository.PaymentScheduleRepository
	accountRepo *repository.AccountRepository
	txRepo      *repository.TransactionRepository
	userRepo    *repository.UserRepository
	cbrService  *CBRService
	emailSvc    *EmailService
	log         *logrus.Logger
}

func NewCreditService(
	creditRepo *repository.CreditRepository,
	schedRepo *repository.PaymentScheduleRepository,
	accountRepo *repository.AccountRepository,
	txRepo *repository.TransactionRepository,
	userRepo *repository.UserRepository,
	cbrService *CBRService,
	emailSvc *EmailService,
	log *logrus.Logger,
) *CreditService {
	return &CreditService{
		creditRepo:  creditRepo,
		schedRepo:   schedRepo,
		accountRepo: accountRepo,
		txRepo:      txRepo,
		userRepo:    userRepo,
		cbrService:  cbrService,
		emailSvc:    emailSvc,
		log:         log,
	}
}

// CreateCredit issues a new credit, calculates annuity payments and creates schedule.
func (s *CreditService) CreateCredit(userID string, req *models.CreateCreditRequest) (*models.Credit, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}

	account, err := s.accountRepo.GetByID(req.AccountID)
	if err != nil {
		return nil, errors.New("счёт не найден")
	}
	if account.UserID != userID {
		return nil, errors.New("доступ запрещён")
	}

	rate, err := s.cbrService.GetKeyRate()
	if err != nil {
		s.log.WithError(err).Warn("Ставка ЦБ РФ недоступна, используется значение по умолчанию 21%")
		rate = 21.0
	}

	monthlyPayment := calculateAnnuity(req.Amount, rate, req.TermMonths)

	tx, err := s.creditRepo.BeginTx()
	if err != nil {
		return nil, fmt.Errorf("начало транзакции: %w", err)
	}
	defer tx.Rollback()

	credit := &models.Credit{
		UserID:         userID,
		AccountID:      req.AccountID,
		Amount:         req.Amount,
		InterestRate:   rate,
		TermMonths:     req.TermMonths,
		MonthlyPayment: monthlyPayment,
		RemainingDebt:  req.Amount,
		Status:         models.CreditStatusActive,
	}
	if err := s.creditRepo.Create(tx, credit); err != nil {
		return nil, fmt.Errorf("создание кредита: %w", err)
	}

	// Build payment schedule
	schedules := buildPaymentSchedule(credit.ID, req.Amount, rate, req.TermMonths)
	if err := s.schedRepo.CreateBatch(tx, schedules); err != nil {
		return nil, fmt.Errorf("создание графика платежей: %w", err)
	}

	// Credit the loan amount to the account
	_, err = s.accountRepo.GetByIDForUpdate(tx, req.AccountID)
	if err != nil {
		return nil, err
	}
	if err := s.accountRepo.UpdateBalance(tx, req.AccountID, account.Balance+req.Amount); err != nil {
		return nil, fmt.Errorf("зачисление на счёт: %w", err)
	}

	toID := req.AccountID
	t := &models.Transaction{
		ToAccountID: &toID,
		Amount:      req.Amount,
		Type:        models.TxTypeCreditIssuance,
		Description: fmt.Sprintf("Выдача кредита #%s", credit.ID),
	}
	if err := s.txRepo.Create(tx, t); err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("подтверждение транзакции: %w", err)
	}

	s.log.WithFields(logrus.Fields{
		"credit_id": credit.ID, "amount": req.Amount, "rate": rate,
	}).Info("Кредит выдан")

	// Send notification (non-blocking)
	go func() {
		user, err := s.userRepo.GetByID(userID)
		if err == nil {
			_ = s.emailSvc.SendCreditIssuedNotification(user.Email, req.Amount, rate, req.TermMonths)
		}
	}()

	return credit, nil
}

func (s *CreditService) GetCreditsByUserID(userID string) ([]*models.Credit, error) {
	return s.creditRepo.GetByUserID(userID)
}

func (s *CreditService) GetSchedule(creditID, userID string) ([]*models.PaymentSchedule, error) {
	credit, err := s.creditRepo.GetByID(creditID)
	if err != nil {
		return nil, errors.New("кредит не найден")
	}
	if credit.UserID != userID {
		return nil, errors.New("доступ запрещён")
	}
	return s.schedRepo.GetByCreditID(creditID)
}

// calculateAnnuity computes monthly annuity payment.
// rate is annual percentage (e.g. 21 for 21%).
func calculateAnnuity(principal, annualRate float64, months int) float64 {
	monthlyRate := annualRate / 100 / 12
	if monthlyRate == 0 {
		return math.Round(principal/float64(months)*100) / 100
	}
	factor := math.Pow(1+monthlyRate, float64(months))
	payment := principal * monthlyRate * factor / (factor - 1)
	return math.Round(payment*100) / 100
}

// buildPaymentSchedule generates annuity payment schedule with principal/interest split.
func buildPaymentSchedule(creditID string, principal, annualRate float64, months int) []*models.PaymentSchedule {
	monthlyRate := annualRate / 100 / 12
	payment := calculateAnnuity(principal, annualRate, months)
	remaining := principal
	now := time.Now()

	schedules := make([]*models.PaymentSchedule, 0, months)
	for i := 1; i <= months; i++ {
		interest := math.Round(remaining*monthlyRate*100) / 100
		principalPart := math.Round((payment-interest)*100) / 100
		if i == months {
			// last payment covers remaining
			principalPart = remaining
			payment = principalPart + interest
		}
		remaining = math.Round((remaining-principalPart)*100) / 100
		if remaining < 0 {
			remaining = 0
		}

		schedules = append(schedules, &models.PaymentSchedule{
			CreditID:    creditID,
			PaymentDate: now.AddDate(0, i, 0),
			Amount:      math.Round(payment*100) / 100,
			Status:      models.PaymentStatusPending,
		})
	}
	return schedules
}
