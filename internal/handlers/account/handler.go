package account

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/JoseTobias/transactions-go/internal/domain"
	"github.com/JoseTobias/transactions-go/internal/handlers"
	"github.com/go-chi/chi/v5"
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
	var request domain.CreateAccountRequest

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

	account, err := h.service.Create(
		r.Context(),
		request.DocumentNumber,
	)
	if err != nil {
		handlers.HandleError(w, err)
		return
	}

	response := domain.AccountResponse{
		AccountID:      account.ID,
		DocumentNumber: account.DocumentNumber,
	}

	handlers.WriteJSON(w, http.StatusCreated, response)
}

func (h *Handler) FindByID(
	w http.ResponseWriter,
	r *http.Request,
) {
	idParam := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idParam, 10, 64)
	if err != nil {
		handlers.WriteError(
			w,
			http.StatusBadRequest,
			"INVALID_ACCOUNT_ID",
			"Invalid account ID",
		)
		return
	}

	account, err := h.service.FindByID(r.Context(), id)
	if err != nil {
		handlers.HandleError(w, err)
		return
	}
	response := domain.AccountResponse{
		AccountID:      account.ID,
		DocumentNumber: account.DocumentNumber,
	}

	handlers.WriteJSON(w, http.StatusOK, response)
}
