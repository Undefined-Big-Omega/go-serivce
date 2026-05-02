package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"bank-api/internal/models"
	"bank-api/pkg/apierr"
)

type CardRepository struct {
	db *sql.DB
}

func NewCardRepository(db *sql.DB) *CardRepository {
	return &CardRepository{db: db}
}

func (r *CardRepository) Create(ctx context.Context, accountID int, numberEnc, numberHMAC, expiryEnc, cvvHash, holderName string) (*models.Card, error) {
	query := `INSERT INTO cards (account_id, number_enc, number_hmac, expiry_enc, cvv_hash, holder_name)
	          VALUES ($1, $2, $3, $4, $5, $6)
	          RETURNING id, account_id, number_enc, number_hmac, expiry_enc, cvv_hash, holder_name, status, created_at`
	card := &models.Card{}
	err := r.db.QueryRowContext(ctx, query, accountID, numberEnc, numberHMAC, expiryEnc, cvvHash, holderName).
		Scan(&card.ID, &card.AccountID, &card.NumberEnc, &card.NumberHMAC, &card.ExpiryEnc, &card.CVVHash, &card.HolderName, &card.Status, &card.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("create card: %w", err)
	}
	return card, nil
}

func (r *CardRepository) GetByID(ctx context.Context, id int) (*models.Card, error) {
	query := `SELECT id, account_id, number_enc, number_hmac, expiry_enc, cvv_hash, holder_name, status, created_at FROM cards WHERE id = $1`
	card := &models.Card{}
	err := r.db.QueryRowContext(ctx, query, id).
		Scan(&card.ID, &card.AccountID, &card.NumberEnc, &card.NumberHMAC, &card.ExpiryEnc, &card.CVVHash, &card.HolderName, &card.Status, &card.CreatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, apierr.ErrNotFound
		}
		return nil, fmt.Errorf("get card: %w", err)
	}
	return card, nil
}

func (r *CardRepository) GetByAccountID(ctx context.Context, accountID int) ([]*models.Card, error) {
	query := `SELECT id, account_id, number_enc, number_hmac, expiry_enc, cvv_hash, holder_name, status, created_at FROM cards WHERE account_id = $1 ORDER BY created_at`
	rows, err := r.db.QueryContext(ctx, query, accountID)
	if err != nil {
		return nil, fmt.Errorf("get cards: %w", err)
	}
	defer rows.Close()

	var cards []*models.Card
	for rows.Next() {
		card := &models.Card{}
		if err := rows.Scan(&card.ID, &card.AccountID, &card.NumberEnc, &card.NumberHMAC, &card.ExpiryEnc, &card.CVVHash, &card.HolderName, &card.Status, &card.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan card: %w", err)
		}
		cards = append(cards, card)
	}
	return cards, rows.Err()
}
