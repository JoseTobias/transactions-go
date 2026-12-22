package domain

import "errors"

var (
	ErrInvalidAccountID      = errors.New("invalid account ID")
	ErrInvalidDocumentNumber = errors.New("invalid document number")
	ErrAccountAlreadyExists  = errors.New("account already exists")
	ErrAccountNotFound       = errors.New("account not found")
	ErrInvalidAmount         = errors.New("invalid amount")
	ErrInvalidOperationType  = errors.New("invalid operation type")
)

type ErrorResponse struct {
	Error ErrorDetail `json:"error"`
}

type ErrorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}
