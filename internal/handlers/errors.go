package handlers

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/JoseTobias/transactions-go/internal/domain"
)

func WriteError(
	w http.ResponseWriter,
	status int,
	code string,
	message string,
) {
	WriteJSON(w, status, domain.ErrorResponse{
		Error: domain.ErrorDetail{
			Code:    code,
			Message: message,
		},
	})
}

func HandleError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrInvalidDocumentNumber):
		WriteError(
			w,
			http.StatusUnprocessableEntity,
			"INVALID_DOCUMENT_NUMBER",
			"Invalid document number",
		)

	case errors.Is(err, domain.ErrInvalidAccountID):
		WriteError(
			w,
			http.StatusUnprocessableEntity,
			"INVALID_ACCOUNT_ID",
			"Invalid account ID",
		)

	case errors.Is(err, domain.ErrAccountAlreadyExists):
		WriteError(
			w,
			http.StatusConflict,
			"ACCOUNT_ALREADY_EXISTS",
			"Account already exists",
		)

	case errors.Is(err, domain.ErrAccountNotFound):
		WriteError(
			w,
			http.StatusNotFound,
			"ACCOUNT_NOT_FOUND",
			"Account not found",
		)

	case errors.Is(err, domain.ErrInvalidAmount):
		WriteError(
			w,
			http.StatusUnprocessableEntity,
			"INVALID_AMOUNT",
			"Amount must be positive and have at most two decimal places",
		)

	case errors.Is(err, domain.ErrInvalidOperationType):
		WriteError(
			w,
			http.StatusUnprocessableEntity,
			"INVALID_OPERATION_TYPE",
			"Invalid operation type",
		)

	default:
		slog.Error("Unexpected error", "error", err)

		WriteError(
			w,
			http.StatusInternalServerError,
			"INTERNAL_SERVER_ERROR",
			"Internal server error",
		)
	}
}

func HandleDecodeError(w http.ResponseWriter, err error) {
	var maxBytesError *http.MaxBytesError

	if errors.As(err, &maxBytesError) {
		WriteError(
			w,
			http.StatusRequestEntityTooLarge,
			"REQUEST_BODY_TOO_LARGE",
			"Request body exceeds the allowed size",
		)
		return
	}

	WriteError(
		w,
		http.StatusBadRequest,
		"INVALID_REQUEST_BODY",
		"Invalid request body",
	)
}
