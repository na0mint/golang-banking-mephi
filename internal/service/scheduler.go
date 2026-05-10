package service

import (
	"fmt"
	"time"

	"github.com/sirupsen/logrus"
	"golang-banking-mephi/internal/models"
	"golang-banking-mephi/internal/repository"
)

const penaltyRate = 0.10 // 10% penalty on overdue payment

type Scheduler struct {
	creditRepo  *repository.CreditRepository
	schedRepo   *repository.PaymentScheduleRepository
	accountRepo *repository.AccountRepository
	txRepo      *repository.TransactionRepository
	userRepo    *repository.UserRepository
	emailSvc    *EmailService
	intervalH   int
	log         *logrus.Logger
}

func NewScheduler(
	creditRepo *repository.CreditRepository,
	schedRepo *repository.PaymentScheduleRepository,
	accountRepo *repository.AccountRepository,
	txRepo *repository.TransactionRepository,
	userRepo *repository.UserRepository,
	emailSvc *EmailService,
	intervalH int,
	log *logrus.Logger,
) *Scheduler {
	return &Scheduler{
		creditRepo:  creditRepo,
		schedRepo:   schedRepo,
		accountRepo: accountRepo,
		txRepo:      txRepo,
		userRepo:    userRepo,
		emailSvc:    emailSvc,
		intervalH:   intervalH,
		log:         log,
	}
}

func (s *Scheduler) Start() {
	interval := time.Duration(s.intervalH) * time.Hour
	s.log.WithField("interval_hours", s.intervalH).Info("Планировщик запущен")
	go func() {
		for {
			s.ProcessOverduePayments()
			time.Sleep(interval)
		}
	}()
}

func (s *Scheduler) ProcessOverduePayments() {
	s.log.Info("Обработка просроченных платежей")
	now := time.Now()

	overdue, err := s.schedRepo.GetOverdue(now)
	if err != nil {
		s.log.WithError(err).Error("Ошибка получения просроченных платежей")
		return
	}

	for _, payment := range overdue {
		s.processPayment(payment, now)
	}
}

func (s *Scheduler) processPayment(payment *models.PaymentSchedule, now time.Time) {
	credit, err := s.creditRepo.GetByID(payment.CreditID)
	if err != nil {
		s.log.WithError(err).WithField("credit_id", payment.CreditID).Error("Кредит не найден")
		return
	}

	tx, err := s.accountRepo.BeginTx()
	if err != nil {
		s.log.WithError(err).Error("Ошибка начала транзакции")
		return
	}
	defer tx.Rollback()

	account, err := s.accountRepo.GetByIDForUpdate(tx, credit.AccountID)
	if err != nil {
		s.log.WithError(err).Error("Ошибка блокировки счёта")
		return
	}

	amount := payment.Amount

	if account.Balance >= amount {
		// Successful payment
		if err := s.accountRepo.UpdateBalance(tx, account.ID, account.Balance-amount); err != nil {
			s.log.WithError(err).Error("Ошибка обновления баланса")
			return
		}

		if err := s.schedRepo.MarkPaid(tx, payment.ID, now); err != nil {
			s.log.WithError(err).Error("Ошибка отметки платежа выполненным")
			return
		}

		newDebt := credit.RemainingDebt - amount
		if newDebt < 0 {
			newDebt = 0
		}
		if err := s.creditRepo.UpdateRemainingDebt(tx, credit.ID, newDebt); err != nil {
			s.log.WithError(err).Error("Ошибка обновления остатка долга")
			return
		}

		fromID := account.ID
		t := &models.Transaction{
			FromAccountID: &fromID,
			Amount:        amount,
			Type:          models.TxTypeCreditPayment,
			Description:   fmt.Sprintf("Автоматический платеж по кредиту #%s", credit.ID[:8]),
		}
		if err := s.txRepo.Create(tx, t); err != nil {
			s.log.WithError(err).Error("Ошибка записи транзакции")
			return
		}

		if newDebt <= 0 {
			if err := s.creditRepo.UpdateStatus(credit.ID, models.CreditStatusClosed); err != nil {
				s.log.WithError(err).Error("Ошибка закрытия кредита")
			}
		}

		if err := tx.Commit(); err != nil {
			s.log.WithError(err).Error("Ошибка подтверждения транзакции")
			return
		}

		s.log.WithFields(logrus.Fields{
			"payment_id": payment.ID, "amount": amount,
		}).Info("Платёж обработан")

		go func() {
			user, err := s.userRepo.GetByID(credit.UserID)
			if err == nil {
				_ = s.emailSvc.SendPaymentNotification(user.Email, amount)
			}
		}()
	} else {
		// Insufficient funds — apply penalty
		penaltyAmount := round2(amount * penaltyRate)
		penalizedAmount := round2(amount + penaltyAmount)

		if err := s.schedRepo.MarkOverdue(tx, payment.ID); err != nil {
			s.log.WithError(err).Error("Ошибка отметки просрочки")
			return
		}
		if err := s.schedRepo.UpdateAmount(tx, payment.ID, penalizedAmount); err != nil {
			s.log.WithError(err).Error("Ошибка обновления суммы")
			return
		}
		if err := s.creditRepo.UpdateStatus(credit.ID, models.CreditStatusOverdue); err != nil {
			s.log.WithError(err).Error("Ошибка обновления статуса кредита")
			return
		}

		if err := tx.Commit(); err != nil {
			s.log.WithError(err).Error("Ошибка подтверждения транзакции")
			return
		}

		s.log.WithFields(logrus.Fields{
			"payment_id": payment.ID, "original": amount, "with_penalty": penalizedAmount,
		}).Warn("Платёж просрочен, применён штраф")

		go func() {
			user, err := s.userRepo.GetByID(credit.UserID)
			if err == nil {
				_ = s.emailSvc.SendOverdueNotification(user.Email, penalizedAmount)
			}
		}()
	}
}
