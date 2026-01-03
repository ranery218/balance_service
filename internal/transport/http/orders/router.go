package ordershttp

import "github.com/go-chi/chi"

func RegisterRoutes(r chi.Router, handler *OrderHandler) {
	r.Route("/orders", func(r chi.Router) {
		r.Post("/", handler.MakeOrder)
		r.Post("/cancel", handler.CancelOrder)
		r.Post("/finish", handler.FinishOrder)
		r.Post("/reports", handler.GetReportList)
	})
}
