package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"bank-api/internal/models"
	"bank-api/pkg/apierr"
)

type CreditRepository struct {
	db *sql.DB
}

func NewCreditRepository(db *sql.DB) *CreditRepository {
	return &CreditRepository{db: db}
}

func (r *CreditRepository) Create(ctx context.Context, tx *sql.Tx, userID, accountID int, amount, rate float64, termMonths int, monthlyPayment float64) (*models.Credit, error) {
	query := `INSERT INTO credits (user_id, account_id, amount, interest_rate, term_months, monthly_payment, remaining_debt)
	          VALUES ($1, $2, $3, $4, $5, $6, $3)
	          RETURNING id, user_id, account_id, amount, interest_rate, term_months, monthly_payment, remaining_debt, status, created_at`
	credit := &models.Credit{}
	err := tx.QueryRowContext(ctx, query, userID, accountID, amount, rate, termMonths, monthlyPayment).
		Scan(&credit.ID, &credit.UserID, &credit.AccountID, &credit.Amount, &credit.InterestRate,
			&credit.TermMonths, &credit.MonthlyPayment, &credit.RemainingDebt, &credit.Status, &credit.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("create credit: %w", err)
	}
	return credit, nil
}

func (r *CreditRepository) GetByID(ctx context.Context, id int) (*models.Credit, error) {
	query := `SELECT id, user_id, account_id, amount, interest_rate, term_months, monthly_payment, remaining_debt, status, created_at
	          FROM credits WHERE id = $1`
	credit := &models.Credit{}
	err := r.db.QueryRowContext(ctx, query, id).
		Scan(&credit.ID, &credit.UserID, &credit.AccountID, &credit.Amount, &credit.InterestRate,
			&credit.TermMonths, &credit.MonthlyPayment, &credit.RemainingDebt, &credit.Status, &credit.CreatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, apierr.ErrNotFound
		}
		return nil, fmt.Errorf("get credit: %w", err)
	}
	return credit, nil
}

func (r *CreditRepository) GetByUserID(ctx context.Context, userID int) ([]*models.Credit, error) {
	query := `SELECT id, user_id, account_id, amount, interest_rate, term_months, monthly_payment, remaining_debt, status, created_at
	          FROM credits WHERE user_id = $1 ORDER BY created_at`
	rows, err := r.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("get credits: %w", err)
	}
	defer rows.Close()

	var credits []*models.Credit
	for rows.Next() {
		credit := &models.Credit{}
		if err := rows.Scan(&credit.ID, &credit.UserID, &credit.AccountID, &credit.Amount, &credit.InterestRate,
			&credit.TermMonths, &credit.MonthlyPayment, &credit.RemainingDebt, &credit.Status, &credit.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan credit: %w", err)
		}
		credits = append(credits, credit)
	}
	return credits, rows.Err()
}

func (r *CreditRepository) GetActiveCreditsByUserID(ctx context.Context, userID int) ([]*models.Credit, error) {
	query := `SELECT id, user_id, account_id, amount, interest_rate, term_months, monthly_payment, remaining_debt, status, created_at
	          FROM credits WHERE user_id = $1 AND status = 'active'`
	rows, err := r.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var credits []*models.Credit
	for rows.Next() {
		credit := &models.Credit{}
		if err := rows.Scan(&credit.ID, &credit.UserID, &credit.AccountID, &credit.Amount, &credit.InterestRate,
			&credit.TermMonths, &credit.MonthlyPayment, &credit.RemainingDebt, &credit.Status, &credit.CreatedAt); err != nil {
			return nil, err
		}
		credits = append(credits, credit)
	}
	return credits, rows.Err()
}

func (r *CreditRepository) UpdateRemainingDebt(ctx context.Context, tx *sql.Tx, creditID int, delta float64) error {
	query := `UPDATE credits SET remaining_debt = remaining_debt + $1 WHERE id = $2`
	_, err := tx.ExecContext(ctx, query, delta, creditID)
	return err
}

func (r *CreditRepository) CloseIfPaid(ctx context.Context, tx *sql.Tx, creditID int) error {
	_, err := tx.ExecContext(ctx, `UPDATE credits SET status = 'closed' WHERE id = $1 AND remaining_debt <= 0`, creditID)
	return err
}
