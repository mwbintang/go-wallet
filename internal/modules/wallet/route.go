package wallet

import "github.com/go-chi/chi/v5"

func RegisterRoutes(r chi.Router, handler *Handler) {
	r.Route("/api/v1/wallet", func(r chi.Router) {
		r.Post("/withdraw", handler.Withdraw)
		r.Get("/balance", handler.GetBalance)
	})
}
