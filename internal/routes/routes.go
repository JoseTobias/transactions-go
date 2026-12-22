package routes

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	accountHandler "github.com/JoseTobias/transactions-go/internal/handlers/account"
	transactionHandler "github.com/JoseTobias/transactions-go/internal/handlers/transaction"
)

func New(
	account *accountHandler.Handler,
	transaction *transactionHandler.Handler,
) http.Handler {
	router := chi.NewRouter()

	router.Use(middleware.RequestID)
	router.Use(middleware.Logger)
	router.Use(middleware.Recoverer)

	router.Post("/accounts", account.Create)
	router.Get("/accounts/{id}", account.FindByID)

	router.Post("/transactions", transaction.Create)

	router.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	return router
}
