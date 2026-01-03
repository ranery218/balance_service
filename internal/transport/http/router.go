package http

import (
	orderhttp "balance-service/internal/transport/http/orders"
	balancehttp "balance-service/internal/transport/http/user_balance"

	"github.com/go-chi/chi"
)

type RouterDeps struct {
	OrdersHandler      *orderhttp.OrderHandler
	UserBalanceHandler *balancehttp.UserBalanceHandler
}

func NewRouterDeps(ordersHandler *orderhttp.OrderHandler, userBalanceHandler *balancehttp.UserBalanceHandler) RouterDeps {
	return RouterDeps{
		OrdersHandler:      ordersHandler,
		UserBalanceHandler: userBalanceHandler,
	}
}

func NewRouter(d RouterDeps) chi.Router {
	router := chi.NewRouter()

	orderhttp.RegisterRoutes(router, d.OrdersHandler)
	balancehttp.RegisterRoutes(router, d.UserBalanceHandler)

	return router
}
