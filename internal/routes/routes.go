package routes

import (
	"net/http"

	"github.com/JoseTobias/transactions-go/internal/handlers/account"
	"github.com/go-chi/chi/middleware"
	"github.com/go-chi/chi/v5"
)

func New(accountHandler *account.Handler) http.Handler {
	router := chi.NewRouter()

	router.Use(middleware.RequestID)
	router.Use(middleware.Logger)
	router.Use(middleware.Recoverer)

	router.Post("/accounts", accountHandler.Create)
	router.Get("/accounts/{id}", accountHandler.FindByID)

	return router
}
