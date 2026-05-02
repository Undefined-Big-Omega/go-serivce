package services

import (
	"context"
	"fmt"
	"math"
	"time"

	"bank-api/internal/models"
	"bank-api/internal/repository"
	"bank-api/pkg/apierr"

	"github.com/sirupsen/logrus"
)

type CreditService struct {
	creditRepo   *repository.CreditRepository
	schedRepo    *repository.PaymentScheduleRepository
	accountRepo  *repository.AccountRepository
	txRepo       *repository.TransactionRepository
	userRepo     *repository.UserRepository
	emailSvc     *EmailService
	log          *logrus.Logger
}

func NewCreditService(
	creditRepo *repository.CreditRepository,
	schedRepo *repository.PaymentScheduleRepository,
	accountRepo *repository.AccountRepository,
	txRepo *repository.TransactionRepository,
	userRepo *repository.UserRepository,
	emailSvc *EmailService,
	log *logrus.Logger,
) *CreditService {
	return &CreditService{
		creditRepo:  creditRepo,
		schedRepo:   schedRepo,
		accountRepo: accountRepo,
		txRepo:      txRepo,
		userRepo:    userRepo,
		emailSvc:    emailSvc,
		log:         log,
	}
}

func calcAnnuityPayment(principal, annualRate float64, months int) float64 {
	if annualRate == 0 {
		return math.Round(principal/float64(months)*100) / 100
	}
	r := annualRate / 12 / 100
	factor := math.Pow(1+r, float64(months))
	payment := principal * r * factor / (factor - 1)
	return math.Round(payment*100) / 100
}

func (s *CreditService) CreateCredit(ctx context.Context, req *models.CreateCreditRequest, userID int) (*models.Credit, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %s", apierr.ErrValidation, err.Error())
	}

	acc, err := s.accountRepo.GetByID(ctx, req.AccountID)
	if err != nil {
		return nil, err
	}
	if acc.UserID != userID {
		return nil, apierr.ErrForbidden
	}

	rate, err := GetCentralBankRate()
	if err != nil {
		s.log.WithError(err).Warn("failed to get CBR rate, using fallback 21%")
		rate = 21.0
	}

	monthlyPayment := calcAnnuityPayment(req.Amount, rate, req.TermMonths)

	tx, err := s.accountRepo.BeginTx(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	credit, err := s.creditRepo.Create(ctx, tx, userID, req.AccountID, req.Amount, rate, req.TermMonths, monthlyPayment)
	if err != nil {
		return nil, err
	}

	if err := s.accountRepo.UpdateBalance(ctx, tx, req.AccountID, req.Amount); err != nil {
		return nil, err
	}
	toID := req.AccountID
	if _, err := s.txRepo.Create(ctx, tx, nil, &toID, req.Amount, models.TransactionTypeLoanIssue,
		fmt.Sprintf("credit #%d issued", credit.ID)); err != nil {
		return nil, fmt.Errorf("record credit issue: %w", err)
	}

	now := time.Now()
	for i := 1; i <= req.TermMonths; i++ {
		dueDate := now.AddDate(0, i, 0)
		if err := s.schedRepo.BulkCreate(ctx, tx, credit.ID, dueDate, monthlyPayment); err != nil {
			return nil, fmt.Errorf("create schedule entry %d: %w", i, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit credit: %w", err)
	}

	s.log.WithFields(logrus.Fields{"credit_id": credit.ID, "amount": req.Amount, "rate": rate}).Info("credit created")

	user, _ := s.userRepo.GetByID(ctx, userID)
	if user != nil {
		body := fmt.Sprintf("<h2>Кредит оформлен</h2><p>Сумма: <strong>%.2f RUB</strong>, срок: %d мес., ежемесячный платёж: <strong>%.2f RUB</strong></p>",
			req.Amount, req.TermMonths, monthlyPayment)
		go s.emailSvc.send(user.Email, "Кредит оформлен", body)
	}

	return credit, nil
}

func (s *CreditService) GetSchedule(ctx context.Context, creditID, userID int) ([]*models.PaymentSchedule, error) {
	credit, err := s.creditRepo.GetByID(ctx, creditID)
	if err != nil {
		return nil, err
	}
	acc, err := s.accountRepo.GetByID(ctx, credit.AccountID)
	if err != nil {
		return nil, err
	}
	if acc.UserID != userID {
		return nil, apierr.ErrForbidden
	}
	return s.schedRepo.GetByCreditID(ctx, creditID)
}

func (s *CreditService) GetUserCredits(ctx context.Context, userID int) ([]*models.Credit, error) {
	return s.creditRepo.GetByUserID(ctx, userID)
}
