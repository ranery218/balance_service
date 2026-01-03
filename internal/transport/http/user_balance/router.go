package userbalancehttp

import "github.com/go-chi/chi"

func RegisterRoutes(r chi.Router, handler *UserBalanceHandler) {
	r.Route("/user-balance", func(r chi.Router) {
		r.Get("/{user_id}", handler.Get)
		r.Post("/", handler.Add)
	})
}
