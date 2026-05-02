package models

import (
	"errors"
	"time"
)

type Credit struct {
	ID             int       `json:"id"`
	UserID         int       `json:"user_id"`
	AccountID      int       `json:"account_id"`
	Amount         float64   `json:"amount"`
	InterestRate   float64   `json:"interest_rate"`
	TermMonths     int       `json:"term_months"`
	MonthlyPayment float64   `json:"monthly_payment"`
	RemainingDebt  float64   `json:"remaining_debt"`
	Status         string    `json:"status"`
	CreatedAt      time.Time `json:"created_at"`
}

type PaymentSchedule struct {
	ID        int        `json:"id"`
	CreditID  int        `json:"credit_id"`
	DueDate   time.Time  `json:"due_date"`
	Amount    float64    `json:"amount"`
	Paid      bool       `json:"paid"`
	PaidAt    *time.Time `json:"paid_at,omitempty"`
	Penalty   float64    `json:"penalty"`
}

type CreateCreditRequest struct {
	AccountID  int     `json:"account_id"`
	Amount     float64 `json:"amount"`
	TermMonths int     `json:"term_months"`
}

func (r *CreateCreditRequest) Validate() error {
	if r.AccountID <= 0 {
		return errors.New("account_id is required")
	}
	if r.Amount < 1000 {
		return errors.New("minimum credit amount is 1000 RUB")
	}
	if r.TermMonths < 1 || r.TermMonths > 360 {
		return errors.New("term must be between 1 and 360 months")
	}
	return nil
}
