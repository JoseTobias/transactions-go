package domain

import (
	"encoding/json"
	"time"
)

type Transaction struct {
	ID              int64
	AccountID       int64
	OperationTypeID OperationType
	Amount          Money
	EventDate       time.Time
}

type CreateTransactionRequest struct {
	AccountID       int64           `json:"account_id"`
	OperationTypeID OperationType   `json:"operation_type_id"`
	Amount          json.RawMessage `json:"amount"`
}

type TransactionResponse struct {
	TransactionID   int64         `json:"transaction_id"`
	AccountID       int64         `json:"account_id"`
	OperationTypeID OperationType `json:"operation_type_id"`
	Amount          Money         `json:"amount"`
	EventDate       time.Time     `json:"event_date"`
}

func NewTransaction(
	accountID int64,
	operationType OperationType,
	amount Money,
) (Transaction, error) {
	if accountID <= 0 {
		return Transaction{}, ErrInvalidAccountID
	}

	signedAmount, err := operationType.ApplySign(amount)
	if err != nil {
		return Transaction{}, err
	}

	return Transaction{
		AccountID:       accountID,
		OperationTypeID: operationType,
		Amount:          signedAmount,
		EventDate:       time.Now().UTC(),
	}, nil
}
