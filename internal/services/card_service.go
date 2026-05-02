package services

import (
	"context"
	"fmt"

	"bank-api/internal/models"
	"bank-api/internal/repository"
	"bank-api/pkg/apierr"
	"bank-api/pkg/crypto"

	"github.com/sirupsen/logrus"
)

type CardService struct {
	cardRepo    *repository.CardRepository
	accountRepo *repository.AccountRepository
	txRepo      *repository.TransactionRepository
	pgpKey      string
	hmacSecret  []byte
	log         *logrus.Logger
}

func NewCardService(
	cardRepo *repository.CardRepository,
	accountRepo *repository.AccountRepository,
	txRepo *repository.TransactionRepository,
	pgpKey string,
	hmacSecret []byte,
	log *logrus.Logger,
) *CardService {
	return &CardService{
		cardRepo:    cardRepo,
		accountRepo: accountRepo,
		txRepo:      txRepo,
		pgpKey:      pgpKey,
		hmacSecret:  hmacSecret,
		log:         log,
	}
}

func (s *CardService) IssueCard(ctx context.Context, req *models.CreateCardRequest, userID int) (*models.CardResponse, error) {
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

	cardNumber := crypto.GenerateCardNumber()
	expiry := crypto.GenerateExpiry()
	cvv := crypto.GenerateCVV()

	var numberEnc, expiryEnc string
	if s.pgpKey != "" {
		numberEnc, err = crypto.EncryptPGP(cardNumber, s.pgpKey)
		if err != nil {
			return nil, fmt.Errorf("encrypt card number: %w", err)
		}
		expiryEnc, err = crypto.EncryptPGP(expiry, s.pgpKey)
		if err != nil {
			return nil, fmt.Errorf("encrypt expiry: %w", err)
		}
	} else {
		numberEnc = cardNumber
		expiryEnc = expiry
	}

	numberHMAC := crypto.ComputeHMAC(cardNumber, s.hmacSecret)
	cvvHash, err := crypto.HashCVV(cvv)
	if err != nil {
		return nil, fmt.Errorf("hash cvv: %w", err)
	}

	card, err := s.cardRepo.Create(ctx, req.AccountID, numberEnc, numberHMAC, expiryEnc, cvvHash, req.HolderName)
	if err != nil {
		return nil, err
	}

	s.log.WithFields(logrus.Fields{"card_id": card.ID, "account_id": req.AccountID}).Info("card issued")

	return &models.CardResponse{
		ID:         card.ID,
		AccountID:  card.AccountID,
		Number:     cardNumber,
		Expiry:     expiry,
		HolderName: card.HolderName,
		Status:     card.Status,
		CreatedAt:  card.CreatedAt,
	}, nil
}

func (s *CardService) GetCards(ctx context.Context, accountID, userID int) ([]*models.CardResponse, error) {
	acc, err := s.accountRepo.GetByID(ctx, accountID)
	if err != nil {
		return nil, err
	}
	if acc.UserID != userID {
		return nil, apierr.ErrForbidden
	}

	cards, err := s.cardRepo.GetByAccountID(ctx, accountID)
	if err != nil {
		return nil, err
	}

	var responses []*models.CardResponse
	for _, card := range cards {
		resp := &models.CardResponse{
			ID:         card.ID,
			AccountID:  card.AccountID,
			Number:     "****-****-****-" + card.NumberHMAC[:4],
			Expiry:     "**/**",
			HolderName: card.HolderName,
			Status:     card.Status,
			CreatedAt:  card.CreatedAt,
		}
		responses = append(responses, resp)
	}
	return responses, nil
}

func (s *CardService) PayWithCard(ctx context.Context, cardID, userID int, amount float64, description string) error {
	if amount <= 0 {
		return fmt.Errorf("%w: amount must be positive", apierr.ErrValidation)
	}

	card, err := s.cardRepo.GetByID(ctx, cardID)
	if err != nil {
		return err
	}

	acc, err := s.accountRepo.GetByID(ctx, card.AccountID)
	if err != nil {
		return err
	}
	if acc.UserID != userID {
		return apierr.ErrForbidden
	}
	if card.Status != "active" {
		return fmt.Errorf("%w: card", apierr.ErrInactive)
	}

	tx, err := s.accountRepo.BeginTx(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	locked, err := s.accountRepo.GetForUpdate(ctx, tx, card.AccountID)
	if err != nil {
		return err
	}
	if locked.Balance < amount {
		return apierr.ErrInsufficientFunds
	}

	if err := s.accountRepo.UpdateBalance(ctx, tx, card.AccountID, -amount); err != nil {
		return err
	}
	fromID := card.AccountID
	if _, err := s.txRepo.Create(ctx, tx, &fromID, nil, amount, models.TransactionTypeCardPayment, description); err != nil {
		return fmt.Errorf("record card payment: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit card payment: %w", err)
	}

	s.log.WithFields(logrus.Fields{"card_id": cardID, "amount": amount}).Info("card payment completed")
	return nil
}
