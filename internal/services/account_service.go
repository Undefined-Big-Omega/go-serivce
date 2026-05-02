package services

import (
	"context"
	"fmt"

	"bank-api/internal/models"
	"bank-api/internal/repository"
	"bank-api/pkg/apierr"

	"github.com/sirupsen/logrus"
)

type AccountService struct {
	accountRepo *repository.AccountRepository
	txRepo      *repository.TransactionRepository
	log         *logrus.Logger
}

func NewAccountService(accountRepo *repository.AccountRepository, txRepo *repository.TransactionRepository, log *logrus.Logger) *AccountService {
	return &AccountService{accountRepo: accountRepo, txRepo: txRepo, log: log}
}

func (s *AccountService) CreateAccount(ctx context.Context, userID int, currency string) (*models.Account, error) {
	if currency == "" {
		currency = "RUB"
	}
	if currency != "RUB" {
		return nil, fmt.Errorf("%w: only RUB currency is supported", apierr.ErrValidation)
	}
	acc, err := s.accountRepo.Create(ctx, userID, currency)
	if err != nil {
		return nil, err
	}
	s.log.WithFields(logrus.Fields{"user_id": userID, "account_id": acc.ID}).Info("account created")
	return acc, nil
}

func (s *AccountService) GetUserAccounts(ctx context.Context, userID int) ([]*models.Account, error) {
	return s.accountRepo.GetByUserID(ctx, userID)
}

func (s *AccountService) GetAccount(ctx context.Context, accountID, userID int) (*models.Account, error) {
	acc, err := s.accountRepo.GetByID(ctx, accountID)
	if err != nil {
		return nil, err
	}
	if acc.UserID != userID {
		return nil, apierr.ErrForbidden
	}
	return acc, nil
}

func (s *AccountService) Deposit(ctx context.Context, accountID, userID int, amount float64) (*models.Account, error) {
	if amount <= 0 {
		return nil, fmt.Errorf("%w: amount must be positive", apierr.ErrValidation)
	}
	acc, err := s.accountRepo.GetByID(ctx, accountID)
	if err != nil {
		return nil, err
	}
	if acc.UserID != userID {
		return nil, apierr.ErrForbidden
	}
	if acc.Status != "active" {
		return nil, apierr.ErrInactive
	}

	tx, err := s.accountRepo.BeginTx(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if err := s.accountRepo.UpdateBalance(ctx, tx, accountID, amount); err != nil {
		return nil, err
	}
	toID := accountID
	if _, err := s.txRepo.Create(ctx, tx, nil, &toID, amount, models.TransactionTypeDeposit, "deposit"); err != nil {
		return nil, fmt.Errorf("record deposit: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit deposit: %w", err)
	}

	s.log.WithFields(logrus.Fields{"account_id": accountID, "amount": amount}).Info("deposit completed")
	return s.accountRepo.GetByID(ctx, accountID)
}

func (s *AccountService) Withdraw(ctx context.Context, accountID, userID int, amount float64) (*models.Account, error) {
	if amount <= 0 {
		return nil, fmt.Errorf("%w: amount must be positive", apierr.ErrValidation)
	}

	tx, err := s.accountRepo.BeginTx(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	acc, err := s.accountRepo.GetForUpdate(ctx, tx, accountID)
	if err != nil {
		return nil, err
	}
	if acc.UserID != userID {
		return nil, apierr.ErrForbidden
	}
	if acc.Status != "active" {
		return nil, apierr.ErrInactive
	}
	if acc.Balance < amount {
		return nil, apierr.ErrInsufficientFunds
	}

	if err := s.accountRepo.UpdateBalance(ctx, tx, accountID, -amount); err != nil {
		return nil, err
	}
	fromID := accountID
	if _, err := s.txRepo.Create(ctx, tx, &fromID, nil, amount, models.TransactionTypeWithdraw, "withdraw"); err != nil {
		return nil, fmt.Errorf("record withdraw: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit withdraw: %w", err)
	}

	s.log.WithFields(logrus.Fields{"account_id": accountID, "amount": amount}).Info("withdrawal completed")
	return s.accountRepo.GetByID(ctx, accountID)
}

func (s *AccountService) Transfer(ctx context.Context, req *models.TransferRequest, userID int) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("%w: %s", apierr.ErrValidation, err.Error())
	}

	fromAcc, err := s.accountRepo.GetByID(ctx, req.FromAccountID)
	if err != nil {
		return err
	}
	if fromAcc.UserID != userID {
		return apierr.ErrForbidden
	}
	if fromAcc.Status != "active" {
		return fmt.Errorf("%w: source account", apierr.ErrInactive)
	}

	toAcc, err := s.accountRepo.GetByID(ctx, req.ToAccountID)
	if err != nil {
		return err
	}
	if toAcc.Status != "active" {
		return fmt.Errorf("%w: destination account", apierr.ErrInactive)
	}

	tx, err := s.accountRepo.BeginTx(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	locked, err := s.accountRepo.GetForUpdate(ctx, tx, req.FromAccountID)
	if err != nil {
		return err
	}
	if locked.Balance < req.Amount {
		return apierr.ErrInsufficientFunds
	}

	if err := s.accountRepo.UpdateBalance(ctx, tx, req.FromAccountID, -req.Amount); err != nil {
		return err
	}
	if err := s.accountRepo.UpdateBalance(ctx, tx, req.ToAccountID, req.Amount); err != nil {
		return err
	}

	fromID := req.FromAccountID
	toID := req.ToAccountID
	desc := req.Description
	if desc == "" {
		desc = "transfer"
	}
	if _, err := s.txRepo.Create(ctx, tx, &fromID, &toID, req.Amount, models.TransactionTypeTransfer, desc); err != nil {
		return fmt.Errorf("record transfer: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit transfer: %w", err)
	}

	s.log.WithFields(logrus.Fields{"from": req.FromAccountID, "to": req.ToAccountID, "amount": req.Amount}).Info("transfer completed")
	return nil
}

func (s *AccountService) GetTransactions(ctx context.Context, accountID, userID int) ([]*models.Transaction, error) {
	acc, err := s.accountRepo.GetByID(ctx, accountID)
	if err != nil {
		return nil, err
	}
	if acc.UserID != userID {
		return nil, apierr.ErrForbidden
	}
	return s.txRepo.GetByAccountID(ctx, accountID)
}
