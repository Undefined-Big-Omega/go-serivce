package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"bank-api/internal/models"
)

type TransactionRepository struct {
	db *sql.DB
}

func NewTransactionRepository(db *sql.DB) *TransactionRepository {
	return &TransactionRepository{db: db}
}

func (r *TransactionRepository) Create(ctx context.Context, tx *sql.Tx, fromID, toID *int, amount float64, txType, description string) (*models.Transaction, error) {
	query := `INSERT INTO transactions (from_account_id, to_account_id, amount, type, description)
	          VALUES ($1, $2, $3, $4, $5)
	          RETURNING id, from_account_id, to_account_id, amount, type, description, created_at`

	t := &models.Transaction{}
	var err error
	if tx != nil {
		err = tx.QueryRowContext(ctx, query, fromID, toID, amount, txType, description).
			Scan(&t.ID, &t.FromAccountID, &t.ToAccountID, &t.Amount, &t.Type, &t.Description, &t.CreatedAt)
	} else {
		err = r.db.QueryRowContext(ctx, query, fromID, toID, amount, txType, description).
			Scan(&t.ID, &t.FromAccountID, &t.ToAccountID, &t.Amount, &t.Type, &t.Description, &t.CreatedAt)
	}
	if err != nil {
		return nil, fmt.Errorf("create transaction: %w", err)
	}
	return t, nil
}

func (r *TransactionRepository) GetByAccountID(ctx context.Context, accountID int) ([]*models.Transaction, error) {
	query := `SELECT id, from_account_id, to_account_id, amount, type, description, created_at
	          FROM transactions
	          WHERE from_account_id = $1 OR to_account_id = $1
	          ORDER BY created_at DESC`
	rows, err := r.db.QueryContext(ctx, query, accountID)
	if err != nil {
		return nil, fmt.Errorf("get transactions: %w", err)
	}
	defer rows.Close()

	var txs []*models.Transaction
	for rows.Next() {
		t := &models.Transaction{}
		if err := rows.Scan(&t.ID, &t.FromAccountID, &t.ToAccountID, &t.Amount, &t.Type, &t.Description, &t.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan transaction: %w", err)
		}
		txs = append(txs, t)
	}
	return txs, rows.Err()
}

func (r *TransactionRepository) GetMonthlyStats(ctx context.Context, accountID int, year, month int) (income, expense float64, err error) {
	query := `SELECT
		COALESCE(SUM(CASE WHEN to_account_id = $1 AND type IN ('deposit','transfer','loan_issue') THEN amount ELSE 0 END), 0),
		COALESCE(SUM(CASE WHEN from_account_id = $1 AND type IN ('withdraw','transfer','card_payment','loan_repay','penalty') THEN amount ELSE 0 END), 0)
	FROM transactions
	WHERE (from_account_id = $1 OR to_account_id = $1)
	  AND EXTRACT(YEAR FROM created_at) = $2
	  AND EXTRACT(MONTH FROM created_at) = $3`

	err = r.db.QueryRowContext(ctx, query, accountID, year, month).Scan(&income, &expense)
	return
}

func (r *TransactionRepository) GetScheduledPayments(ctx context.Context, accountID int, from, to time.Time) ([]*models.PaymentSchedule, error) {
	query := `SELECT ps.id, ps.credit_id, ps.due_date, ps.amount, ps.paid, ps.paid_at, ps.penalty
	          FROM payment_schedules ps
	          JOIN credits c ON c.id = ps.credit_id
	          WHERE c.account_id = $1 AND ps.paid = FALSE AND ps.due_date BETWEEN $2 AND $3
	          ORDER BY ps.due_date`
	rows, err := r.db.QueryContext(ctx, query, accountID, from, to)
	if err != nil {
		return nil, fmt.Errorf("get scheduled payments: %w", err)
	}
	defer rows.Close()

	var schedules []*models.PaymentSchedule
	for rows.Next() {
		ps := &models.PaymentSchedule{}
		if err := rows.Scan(&ps.ID, &ps.CreditID, &ps.DueDate, &ps.Amount, &ps.Paid, &ps.PaidAt, &ps.Penalty); err != nil {
			return nil, err
		}
		schedules = append(schedules, ps)
	}
	return schedules, rows.Err()
}
