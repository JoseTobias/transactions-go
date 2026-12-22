package transaction

import (
	"encoding/json"
	"io"
	"net/http"

	"github.com/JoseTobias/transactions-go/internal/domain"
	"github.com/JoseTobias/transactions-go/internal/handlers"
)

type Handler struct {
	service Service
}

func New(service Service) *Handler {
	return &Handler{
		service: service,
	}
}

func (h *Handler) Create(
	w http.ResponseWriter,
	r *http.Request,
) {
	var request domain.CreateTransactionRequest

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&request); err != nil {
		handlers.WriteError(
			w,
			http.StatusBadRequest,
			"INVALID_REQUEST_BODY",
			"Invalid request body",
		)
		return
	}

	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		handlers.WriteError(
			w,
			http.StatusBadRequest,
			"INVALID_REQUEST_BODY",
			"Request body must contain a single JSON object",
		)
		return
	}

	if len(request.Amount) > 0 {
		first := request.Amount[0]

		if first != '-' && (first < '0' || first > '9') {
			handlers.WriteError(
				w,
				http.StatusBadRequest,
				"INVALID_REQUEST_BODY",
				"Amount must be a number",
			)
			return
		}
	}

	transaction, err := h.service.Create(
		r.Context(),
		request.AccountID,
		request.OperationTypeID,
		string(request.Amount),
	)
	if err != nil {
		handlers.HandleError(w, err)
		return
	}

	response := domain.TransactionResponse{
		TransactionID:   transaction.ID,
		AccountID:       transaction.AccountID,
		OperationTypeID: transaction.OperationTypeID,
		Amount:          transaction.Amount,
		EventDate:       transaction.EventDate,
	}

	handlers.WriteJSON(w, http.StatusCreated, response)
}
