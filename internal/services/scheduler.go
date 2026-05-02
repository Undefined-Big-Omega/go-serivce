package services

import (
	"context"
	"fmt"
	"math"
	"time"

	"bank-api/internal/models"
	"bank-api/internal/repository"

	"github.com/sirupsen/logrus"
)

type Scheduler struct {
	schedRepo   *repository.PaymentScheduleRepository
	accountRepo *repository.AccountRepository
	creditRepo  *repository.CreditRepository
	txRepo      *repository.TransactionRepository
	userRepo    *repository.UserRepository
	emailSvc    *EmailService
	log         *logrus.Logger
	done        chan struct{}
}

func NewScheduler(
	schedRepo *repository.PaymentScheduleRepository,
	accountRepo *repository.AccountRepository,
	creditRepo *repository.CreditRepository,
	txRepo *repository.TransactionRepository,
	userRepo *repository.UserRepository,
	emailSvc *EmailService,
	log *logrus.Logger,
) *Scheduler {
	return &Scheduler{
		schedRepo:   schedRepo,
		accountRepo: accountRepo,
		creditRepo:  creditRepo,
		txRepo:      txRepo,
		userRepo:    userRepo,
		emailSvc:    emailSvc,
		log:         log,
		done:        make(chan struct{}),
	}
}

// Start runs the scheduler immediately and then every 12 hours.
func (s *Scheduler) Start() {
	go func() {
		s.processOverdue()
		ticker := time.NewTicker(12 * time.Hour)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				s.processOverdue()
			case <-s.done:
				return
			}
		}
	}()
}

// Stop signals the scheduler to stop gracefully.
func (s *Scheduler) Stop() {
	close(s.done)
}

func (s *Scheduler) processOverdue() {
	ctx := context.Background()
	s.log.Info("scheduler: processing overdue payments")

	schedules, err := s.schedRepo.GetOverdue(ctx)
	if err != nil {
		s.log.WithError(err).Error("scheduler: failed to get overdue payments")
		return
	}

	for _, ps := range schedules {
		if err := s.processOne(ctx, ps); err != nil {
			s.log.WithError(err).WithField("schedule_id", ps.ID).Error("scheduler: failed to process payment")
		}
	}
}

func (s *Scheduler) processOne(ctx context.Context, ps *models.PaymentSchedule) error {
	credit, err := s.creditRepo.GetByID(ctx, ps.CreditID)
	if err != nil {
		return fmt.Errorf("get credit: %w", err)
	}

	tx, err := s.accountRepo.BeginTx(ctx)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback()

	acc, err := s.accountRepo.GetForUpdate(ctx, tx, credit.AccountID)
	if err != nil {
		return fmt.Errorf("get account: %w", err)
	}

	// Overdue payment always incurs a 10% penalty
	penalty := math.Round(ps.Amount*0.10*100) / 100
	totalDue := ps.Amount + penalty
	s.log.WithFields(logrus.Fields{"schedule_id": ps.ID, "penalty": penalty}).Warn("scheduler: penalty applied")

	if acc.Balance < totalDue {
		s.log.Warnf("scheduler: insufficient funds for schedule %d (balance=%.2f due=%.2f), skipping", ps.ID, acc.Balance, totalDue)
		return nil
	}

	if err := s.accountRepo.UpdateBalance(ctx, tx, acc.ID, -totalDue); err != nil {
		return fmt.Errorf("deduct payment: %w", err)
	}

	fromID := acc.ID
	if _, err := s.txRepo.Create(ctx, tx, &fromID, nil, totalDue, models.TransactionTypeLoanRepay,
		fmt.Sprintf("credit #%d payment", credit.ID)); err != nil {
		return fmt.Errorf("record payment tx: %w", err)
	}

	if err := s.schedRepo.MarkPaid(ctx, tx, ps.ID, penalty); err != nil {
		return fmt.Errorf("mark paid: %w", err)
	}

	if err := s.creditRepo.UpdateRemainingDebt(ctx, tx, credit.ID, -ps.Amount); err != nil {
		return fmt.Errorf("update debt: %w", err)
	}
	s.creditRepo.CloseIfPaid(ctx, tx, credit.ID)

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit: %w", err)
	}

	s.log.WithFields(logrus.Fields{"schedule_id": ps.ID, "amount": totalDue, "penalty": penalty}).Info("scheduler: payment processed")

	user, _ := s.userRepo.GetByID(ctx, acc.UserID)
	if user != nil {
		if penalty > 0 {
			go s.emailSvc.SendPenaltyNotification(user.Email, penalty, totalDue, credit.ID)
		} else {
			go s.emailSvc.SendPaymentNotification(user.Email, totalDue, credit.ID)
		}
	}
	return nil
}
