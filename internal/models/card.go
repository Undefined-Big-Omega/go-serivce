package models

import (
	"errors"
	"time"
)

type Card struct {
	ID         int       `json:"id"`
	AccountID  int       `json:"account_id"`
	NumberEnc  string    `json:"-"`
	NumberHMAC string    `json:"-"`
	ExpiryEnc  string    `json:"-"`
	CVVHash    string    `json:"-"`
	HolderName string    `json:"holder_name"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
}

// CardResponse is returned to the card owner with decrypted data
type CardResponse struct {
	ID         int       `json:"id"`
	AccountID  int       `json:"account_id"`
	Number     string    `json:"number"`
	Expiry     string    `json:"expiry"`
	HolderName string    `json:"holder_name"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
}

type CreateCardRequest struct {
	AccountID  int    `json:"account_id"`
	HolderName string `json:"holder_name"`
}

type CardPaymentRequest struct {
	Amount      float64 `json:"amount"`
	Description string  `json:"description"`
}

func (r *CreateCardRequest) Validate() error {
	if r.AccountID <= 0 {
		return errors.New("account_id is required")
	}
	if len(r.HolderName) < 2 {
		return errors.New("holder_name is required")
	}
	return nil
}
