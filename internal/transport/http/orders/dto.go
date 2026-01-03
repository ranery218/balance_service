package ordershttp

import "balance-service/internal/domain/entities"

type OrderRequest struct {
	UserID    string `json:"user_id"`
	ServiceID string `json:"service_id"`
	OrderID   string `json:"order_id"`
}

type MakeOrderRequest struct {
	UserID    string  `json:"user_id"`
	ServiceID string  `json:"service_id"`
	OrderID   string  `json:"order_id"`
	Cost      float64 `json:"cost"`
}

type OrderResponse struct {
	UserID    string  `json:"user_id"`
	ServiceID string  `json:"service_id"`
	OrderID   string  `json:"order_id"`
	Cost      float64 `json:"cost"`
}

type UserBalanceResponse struct {
	UserID  string  `json:"user_id"`
	Balance float64 `json:"balance"`
}

type GetReportListRequest struct {
	UserID    *string `json:"user_id"`
	ServiceID *string `json:"service_id"`
	OrderID   *string `json:"order_id"`
}

type ReportList struct {
	Entries []entities.ReportEntry `json:"entries"`
}
