package domain

import (
	"strings"
	"time"
)

type Account struct {
	ID             int64
	DocumentNumber string
	CreatedAt      time.Time
}

type CreateAccountRequest struct {
	DocumentNumber string `json:"document_number"`
}

type AccountResponse struct {
	AccountID      int64  `json:"account_id"`
	DocumentNumber string `json:"document_number"`
}

func NewAccount(documentNumber string) (Account, error) {
	documentNumber = strings.TrimSpace(documentNumber)

	if documentNumber == "" {
		return Account{}, ErrInvalidDocumentNumber
	}

	return Account{
		DocumentNumber: documentNumber,
	}, nil
}
