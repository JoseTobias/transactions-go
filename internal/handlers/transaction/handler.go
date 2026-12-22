package transaction

import (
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
	request, err := handlers.DecodeJSON[domain.CreateTransactionRequest](w, r)
	if err != nil {
		handlers.HandleDecodeError(w, err)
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
