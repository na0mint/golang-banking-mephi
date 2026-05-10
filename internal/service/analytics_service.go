package service

import (
	"errors"
	"fmt"
	"time"

	"github.com/sirupsen/logrus"
	"golang-banking-mephi/internal/models"
	"golang-banking-mephi/internal/repository"
)

type MonthlyStats struct {
	Period   string  `json:"period"`
	Income   float64 `json:"income"`
	Expenses float64 `json:"expenses"`
	Net      float64 `json:"net"`
}

type CreditLoad struct {
	TotalDebt          float64 `json:"total_debt"`
	MonthlyObligations float64 `json:"monthly_obligations"`
	ActiveCredits      int     `json:"active_credits"`
}

type BalanceForecast struct {
	Days            int              `json:"days"`
	CurrentBalance  float64          `json:"current_balance"`
	ForecastBalance float64          `json:"forecast_balance"`
	ScheduledEvents []ForecastEvent  `json:"scheduled_events"`
}

type ForecastEvent struct {
	Date        string  `json:"date"`
	Amount      float64 `json:"amount"`
	Type        string  `json:"type"`
	Description string  `json:"description"`
}

type AnalyticsService struct {
	accountRepo *repository.AccountRepository
	txRepo      *repository.TransactionRepository
	creditRepo  *repository.CreditRepository
	schedRepo   *repository.PaymentScheduleRepository
	log         *logrus.Logger
}

func NewAnalyticsService(
	accountRepo *repository.AccountRepository,
	txRepo *repository.TransactionRepository,
	creditRepo *repository.CreditRepository,
	schedRepo *repository.PaymentScheduleRepository,
	log *logrus.Logger,
) *AnalyticsService {
	return &AnalyticsService{
		accountRepo: accountRepo,
		txRepo:      txRepo,
		creditRepo:  creditRepo,
		schedRepo:   schedRepo,
		log:         log,
	}
}

func (s *AnalyticsService) GetMonthlyStats(userID string) ([]*MonthlyStats, error) {
	accounts, err := s.accountRepo.GetByUserID(userID)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	var stats []*MonthlyStats

	for i := 0; i < 3; i++ {
		monthStart := time.Date(now.Year(), now.Month()-time.Month(i), 1, 0, 0, 0, 0, time.UTC)
		monthEnd := monthStart.AddDate(0, 1, 0)

		var income, expenses float64
		for _, acc := range accounts {
			txs, err := s.txRepo.GetByAccountIDAndPeriod(acc.ID, monthStart, monthEnd)
			if err != nil {
				continue
			}
			for _, tx := range txs {
				switch tx.Type {
				case models.TxTypeDeposit, models.TxTypeCreditIssuance:
					income += tx.Amount
				case models.TxTypeWithdrawal, models.TxTypeCreditPayment, models.TxTypePenalty:
					expenses += tx.Amount
				case models.TxTypeTransfer:
					if tx.ToAccountID != nil && isOwnAccount(accounts, *tx.ToAccountID) {
						// internal transfer — skip for P&L
					} else if tx.FromAccountID != nil && isOwnAccount(accounts, *tx.FromAccountID) {
						expenses += tx.Amount
					} else {
						income += tx.Amount
					}
				}
			}
		}

		stats = append(stats, &MonthlyStats{
			Period:   monthStart.Format("2006-01"),
			Income:   round2(income),
			Expenses: round2(expenses),
			Net:      round2(income - expenses),
		})
	}
	return stats, nil
}

func (s *AnalyticsService) GetCreditLoad(userID string) (*CreditLoad, error) {
	credits, err := s.creditRepo.GetByUserID(userID)
	if err != nil {
		return nil, err
	}

	load := &CreditLoad{}
	for _, c := range credits {
		if c.Status == models.CreditStatusActive || c.Status == models.CreditStatusOverdue {
			load.TotalDebt += c.RemainingDebt
			load.MonthlyObligations += c.MonthlyPayment
			load.ActiveCredits++
		}
	}
	load.TotalDebt = round2(load.TotalDebt)
	load.MonthlyObligations = round2(load.MonthlyObligations)
	return load, nil
}

func (s *AnalyticsService) PredictBalance(accountID, userID string, days int) (*BalanceForecast, error) {
	if days < 1 || days > 365 {
		return nil, errors.New("количество дней должно быть от 1 до 365")
	}

	account, err := s.accountRepo.GetByID(accountID)
	if err != nil {
		return nil, errors.New("счёт не найден")
	}
	if account.UserID != userID {
		return nil, errors.New("доступ запрещён")
	}

	until := time.Now().AddDate(0, 0, days)
	credits, err := s.creditRepo.GetByUserID(userID)
	if err != nil {
		return nil, err
	}

	var events []ForecastEvent
	forecastBalance := account.Balance

	for _, c := range credits {
		if c.AccountID != accountID {
			continue
		}
		if c.Status != models.CreditStatusActive && c.Status != models.CreditStatusOverdue {
			continue
		}
		schedules, err := s.schedRepo.GetPendingUpTo(c.ID, until)
		if err != nil {
			return nil, fmt.Errorf("получение графика платежей: %w", err)
		}
		for _, s := range schedules {
			forecastBalance -= s.Amount
			events = append(events, ForecastEvent{
				Date:        s.PaymentDate.Format("2006-01-02"),
				Amount:      -s.Amount,
				Type:        "credit_payment",
				Description: fmt.Sprintf("Платеж по кредиту #%s", c.ID[:8]),
			})
		}
	}

	return &BalanceForecast{
		Days:            days,
		CurrentBalance:  round2(account.Balance),
		ForecastBalance: round2(forecastBalance),
		ScheduledEvents: events,
	}, nil
}

func isOwnAccount(accounts []*models.Account, id string) bool {
	for _, a := range accounts {
		if a.ID == id {
			return true
		}
	}
	return false
}

func round2(v float64) float64 {
	return float64(int(v*100+0.5)) / 100
}
