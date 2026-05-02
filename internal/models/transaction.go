package models

import (
	"errors"
	"time"
)

type Transaction struct {
	ID            int       `json:"id"`
	FromAccountID *int      `json:"from_account_id"`
	ToAccountID   *int      `json:"to_account_id"`
	Amount        float64   `json:"amount"`
	Type          string    `json:"type"`
	Description   string    `json:"description"`
	CreatedAt     time.Time `json:"created_at"`
}

const (
	TransactionTypeDeposit    = "deposit"
	TransactionTypeWithdraw   = "withdraw"
	TransactionTypeTransfer   = "transfer"
	TransactionTypeLoanIssue  = "loan_issue"
	TransactionTypeLoanRepay  = "loan_repay"
	TransactionTypePenalty    = "penalty"
	TransactionTypeCardPayment = "card_payment"
)

type TransferRequest struct {
	FromAccountID int     `json:"from_account_id"`
	ToAccountID   int     `json:"to_account_id"`
	Amount        float64 `json:"amount"`
	Description   string  `json:"description"`
}

func (r *TransferRequest) Validate() error {
	if r.FromAccountID <= 0 || r.ToAccountID <= 0 {
		return errors.New("account IDs are required")
	}
	if r.FromAccountID == r.ToAccountID {
		return errors.New("cannot transfer to the same account")
	}
	if r.Amount <= 0 {
		return errors.New("amount must be positive")
	}
	return nil
}
