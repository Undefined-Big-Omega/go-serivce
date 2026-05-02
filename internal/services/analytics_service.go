package services

import (
	"context"
	"fmt"
	"time"

	"bank-api/internal/models"
	"bank-api/internal/repository"
	"bank-api/pkg/apierr"

	"github.com/sirupsen/logrus"
)

type AnalyticsService struct {
	accountRepo *repository.AccountRepository
	txRepo      *repository.TransactionRepository
	creditRepo  *repository.CreditRepository
	log         *logrus.Logger
}

func NewAnalyticsService(
	accountRepo *repository.AccountRepository,
	txRepo *repository.TransactionRepository,
	creditRepo *repository.CreditRepository,
	log *logrus.Logger,
) *AnalyticsService {
	return &AnalyticsService{
		accountRepo: accountRepo,
		txRepo:      txRepo,
		creditRepo:  creditRepo,
		log:         log,
	}
}

func (s *AnalyticsService) GetMonthlyAnalytics(ctx context.Context, accountID, userID int) (*models.MonthlyAnalytics, error) {
	acc, err := s.accountRepo.GetByID(ctx, accountID)
	if err != nil {
		return nil, err
	}
	if acc.UserID != userID {
		return nil, apierr.ErrForbidden
	}

	now := time.Now()
	income, expense, err := s.txRepo.GetMonthlyStats(ctx, accountID, now.Year(), int(now.Month()))
	if err != nil {
		return nil, fmt.Errorf("get monthly stats: %w", err)
	}

	return &models.MonthlyAnalytics{
		Month:        now.Format("2006-01"),
		TotalIncome:  income,
		TotalExpense: expense,
		NetBalance:   income - expense,
	}, nil
}

func (s *AnalyticsService) GetCreditAnalytics(ctx context.Context, userID int) (*models.CreditAnalytics, error) {
	credits, err := s.creditRepo.GetActiveCreditsByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	var totalDebt, monthlyPayments float64
	for _, c := range credits {
		totalDebt += c.RemainingDebt
		monthlyPayments += c.MonthlyPayment
	}

	accounts, err := s.accountRepo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	var totalBalance float64
	for _, a := range accounts {
		totalBalance += a.Balance
	}

	var ratio float64
	if totalBalance > 0 {
		ratio = totalDebt / totalBalance
	}

	return &models.CreditAnalytics{
		TotalCredits:    len(credits),
		TotalDebt:       totalDebt,
		MonthlyPayments: monthlyPayments,
		DebtToIncome:    ratio,
	}, nil
}

func (s *AnalyticsService) GetBalanceForecast(ctx context.Context, accountID, userID, days int) (*models.BalanceForecast, error) {
	if days > 365 {
		return nil, fmt.Errorf("%w: maximum forecast period is 365 days", apierr.ErrValidation)
	}
	if days <= 0 {
		return nil, fmt.Errorf("%w: days must be positive", apierr.ErrValidation)
	}

	acc, err := s.accountRepo.GetByID(ctx, accountID)
	if err != nil {
		return nil, err
	}
	if acc.UserID != userID {
		return nil, apierr.ErrForbidden
	}

	now := time.Now()
	schedules, err := s.txRepo.GetScheduledPayments(ctx, accountID, now, now.AddDate(0, 0, days))
	if err != nil {
		return nil, fmt.Errorf("get scheduled payments: %w", err)
	}

	deductions := make(map[string]float64)
	for _, ps := range schedules {
		deductions[ps.DueDate.Format("2006-01-02")] += ps.Amount
	}

	balance := acc.Balance
	entries := make([]models.ForecastEntry, 0, days+1)
	for i := 0; i <= days; i++ {
		day := now.AddDate(0, 0, i)
		key := day.Format("2006-01-02")
		if d, ok := deductions[key]; ok {
			balance -= d
		}
		entries = append(entries, models.ForecastEntry{Date: key, Balance: balance})
	}

	return &models.BalanceForecast{Days: days, Forecast: entries}, nil
}
