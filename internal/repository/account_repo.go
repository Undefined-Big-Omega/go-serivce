package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"bank-api/internal/models"
	"bank-api/pkg/apierr"
)

type AccountRepository struct {
	db *sql.DB
}

func NewAccountRepository(db *sql.DB) *AccountRepository {
	return &AccountRepository{db: db}
}

func (r *AccountRepository) Create(ctx context.Context, userID int, currency string) (*models.Account, error) {
	query := `INSERT INTO accounts (user_id, currency)
	          VALUES ($1, $2)
	          RETURNING id, user_id, balance, currency, status, created_at`
	acc := &models.Account{}
	err := r.db.QueryRowContext(ctx, query, userID, currency).
		Scan(&acc.ID, &acc.UserID, &acc.Balance, &acc.Currency, &acc.Status, &acc.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("create account: %w", err)
	}
	return acc, nil
}

func (r *AccountRepository) GetByID(ctx context.Context, id int) (*models.Account, error) {
	query := `SELECT id, user_id, balance, currency, status, created_at FROM accounts WHERE id = $1`
	acc := &models.Account{}
	err := r.db.QueryRowContext(ctx, query, id).
		Scan(&acc.ID, &acc.UserID, &acc.Balance, &acc.Currency, &acc.Status, &acc.CreatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, apierr.ErrNotFound
		}
		return nil, fmt.Errorf("get account: %w", err)
	}
	return acc, nil
}

func (r *AccountRepository) GetByUserID(ctx context.Context, userID int) ([]*models.Account, error) {
	query := `SELECT id, user_id, balance, currency, status, created_at FROM accounts WHERE user_id = $1 ORDER BY created_at`
	rows, err := r.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("get accounts: %w", err)
	}
	defer rows.Close()

	var accounts []*models.Account
	for rows.Next() {
		acc := &models.Account{}
		if err := rows.Scan(&acc.ID, &acc.UserID, &acc.Balance, &acc.Currency, &acc.Status, &acc.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan account: %w", err)
		}
		accounts = append(accounts, acc)
	}
	return accounts, rows.Err()
}

func (r *AccountRepository) UpdateBalance(ctx context.Context, tx *sql.Tx, accountID int, delta float64) error {
	query := `UPDATE accounts SET balance = balance + $1 WHERE id = $2`
	var res sql.Result
	var err error
	if tx != nil {
		res, err = tx.ExecContext(ctx, query, delta, accountID)
	} else {
		res, err = r.db.ExecContext(ctx, query, delta, accountID)
	}
	if err != nil {
		return fmt.Errorf("update balance: %w", err)
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return apierr.ErrNotFound
	}
	return nil
}

func (r *AccountRepository) GetForUpdate(ctx context.Context, tx *sql.Tx, accountID int) (*models.Account, error) {
	query := `SELECT id, user_id, balance, currency, status FROM accounts WHERE id = $1 FOR UPDATE`
	acc := &models.Account{}
	err := tx.QueryRowContext(ctx, query, accountID).
		Scan(&acc.ID, &acc.UserID, &acc.Balance, &acc.Currency, &acc.Status)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, apierr.ErrNotFound
		}
		return nil, fmt.Errorf("get account for update: %w", err)
	}
	return acc, nil
}

func (r *AccountRepository) BeginTx(ctx context.Context) (*sql.Tx, error) {
	return r.db.BeginTx(ctx, nil)
}
