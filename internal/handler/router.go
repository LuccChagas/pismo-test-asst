package handler

import (
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	httpSwagger "github.com/swaggo/http-swagger/v2"

	_ "github.com/LuccChagas/pismo-code/docs"
)

func NewRouter(acctHandler *AccountHandler, txHandler *TransactionHandler) *chi.Mux {
	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Get("/swagger/*", httpSwagger.WrapHandler)

	r.Route("/accounts", func(r chi.Router) {
		r.Post("/", acctHandler.Create)
		r.Get("/{accountId}", acctHandler.GetByID)
	})

	r.Route("/transactions", func(r chi.Router) {
		r.Post("/", txHandler.Create)
	})

	return r
}
