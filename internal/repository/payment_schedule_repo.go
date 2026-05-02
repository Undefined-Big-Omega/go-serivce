package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"bank-api/internal/models"
)

type PaymentScheduleRepository struct {
	db *sql.DB
}

func NewPaymentScheduleRepository(db *sql.DB) *PaymentScheduleRepository {
	return &PaymentScheduleRepository{db: db}
}

func (r *PaymentScheduleRepository) BulkCreate(ctx context.Context, tx *sql.Tx, creditID int, dueDate time.Time, amount float64) error {
	query := `INSERT INTO payment_schedules (credit_id, due_date, amount) VALUES ($1, $2, $3)`
	_, err := tx.ExecContext(ctx, query, creditID, dueDate, amount)
	return err
}

func (r *PaymentScheduleRepository) GetByCreditID(ctx context.Context, creditID int) ([]*models.PaymentSchedule, error) {
	query := `SELECT id, credit_id, due_date, amount, paid, paid_at, penalty FROM payment_schedules WHERE credit_id = $1 ORDER BY due_date`
	rows, err := r.db.QueryContext(ctx, query, creditID)
	if err != nil {
		return nil, fmt.Errorf("get schedule: %w", err)
	}
	defer rows.Close()

	var schedule []*models.PaymentSchedule
	for rows.Next() {
		ps := &models.PaymentSchedule{}
		if err := rows.Scan(&ps.ID, &ps.CreditID, &ps.DueDate, &ps.Amount, &ps.Paid, &ps.PaidAt, &ps.Penalty); err != nil {
			return nil, err
		}
		schedule = append(schedule, ps)
	}
	return schedule, rows.Err()
}

func (r *PaymentScheduleRepository) GetOverdue(ctx context.Context) ([]*models.PaymentSchedule, error) {
	query := `SELECT id, credit_id, due_date, amount, paid, paid_at, penalty FROM payment_schedules
	          WHERE paid = FALSE AND due_date < NOW() ORDER BY due_date`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("get overdue payments: %w", err)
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

func (r *PaymentScheduleRepository) MarkPaid(ctx context.Context, tx *sql.Tx, scheduleID int, penalty float64) error {
	query := `UPDATE payment_schedules SET paid = TRUE, paid_at = NOW(), penalty = $2 WHERE id = $1`
	_, err := tx.ExecContext(ctx, query, scheduleID, penalty)
	return err
}
