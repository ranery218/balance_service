package ordershttp

import (
	cancelApp "balance-service/internal/app/cancel_order"
	finishApp "balance-service/internal/app/finish_order"
	makeApp "balance-service/internal/app/make_order"
	"balance-service/internal/domain"
	"balance-service/internal/transport/http/helpers"
	reportentry "balance-service/internal/usecases/report_entry"
	"errors"
	"net/http"

	"github.com/samber/mo"
)

type OrderHandler struct {
	cancelService        *cancelApp.CancelOrderService
	finishService        *finishApp.FinishOrderService
	makeService          *makeApp.MakeOrderService
	getReportListService *reportentry.GetListService
}

func NewOrderHandler(cancelService *cancelApp.CancelOrderService, finishService *finishApp.FinishOrderService, makeService *makeApp.MakeOrderService, getReportListService *reportentry.GetListService) *OrderHandler {
	return &OrderHandler{
		cancelService:        cancelService,
		finishService:        finishService,
		makeService:          makeService,
		getReportListService: getReportListService,
	}
}

func mapErr(err error) (int, string) {
	switch {
	case errors.Is(err, domain.ErrInvalidCost) || errors.Is(err, domain.ErrNotEnoughBalance) || errors.Is(err, domain.ErrInvalidRequest):
		return http.StatusBadRequest, err.Error()
	default:
		return http.StatusInternalServerError, "Internal server error"
	}
}

func (h *OrderHandler) MakeOrder(w http.ResponseWriter, r *http.Request) {
	reqDTO := MakeOrderRequest{}

	ctx := r.Context()

	if err := helpers.DecodeJSON(r, &reqDTO); err != nil {
		helpers.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	serviceReq := makeApp.MakeOrderRequest{
		UserID:    reqDTO.UserID,
		ServiceID: reqDTO.ServiceID,
		OrderID:   reqDTO.OrderID,
		Cost:      reqDTO.Cost,
	}

	serviceResp, err := h.makeService.MakeOrder(ctx, serviceReq)
	if err != nil {
		code, msg := mapErr(err)
		helpers.WriteError(w, code, msg)
		return
	}

	respDTO := UserBalanceResponse{
		UserID:  serviceResp.UserID,
		Balance: serviceResp.Balance,
	}

	if err := helpers.WriteJSON(w, http.StatusOK, respDTO); err != nil {
		helpers.WriteError(w, http.StatusInternalServerError, err.Error())
		return
	}
}

func (h *OrderHandler) CancelOrder(w http.ResponseWriter, r *http.Request) {
	reqDTO := OrderRequest{}

	ctx := r.Context()

	if err := helpers.DecodeJSON(r, &reqDTO); err != nil {
		helpers.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	serviceReq := cancelApp.CancelOrderRequest{
		UserID:    reqDTO.UserID,
		ServiceID: reqDTO.ServiceID,
		OrderID:   reqDTO.OrderID,
	}

	serviceResp, err := h.cancelService.CancelOrder(ctx, serviceReq)
	if err != nil {
		code, msg := mapErr(err)
		helpers.WriteError(w, code, msg)
		return
	}

	respDTO := UserBalanceResponse{
		UserID:  serviceResp.UserID,
		Balance: serviceResp.Balance,
	}

	if err := helpers.WriteJSON(w, http.StatusOK, respDTO); err != nil {
		helpers.WriteError(w, http.StatusInternalServerError, err.Error())
		return
	}
}

func (h *OrderHandler) FinishOrder(w http.ResponseWriter, r *http.Request) {
	reqDTO := OrderRequest{}

	ctx := r.Context()

	if err := helpers.DecodeJSON(r, &reqDTO); err != nil {
		helpers.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	serviceReq := finishApp.FinishOrderRequest{
		UserID:    reqDTO.UserID,
		ServiceID: reqDTO.ServiceID,
		OrderID:   reqDTO.OrderID,
	}

	serviceResp, err := h.finishService.FinishOrder(ctx, serviceReq)
	if err != nil {
		code, msg := mapErr(err)
		helpers.WriteError(w, code, msg)
		return
	}

	respDTO := OrderResponse{
		UserID:    serviceResp.UserID,
		ServiceID: serviceResp.ServiceID,
		OrderID:   serviceResp.OrderID,
		Cost:      serviceResp.Cost,
	}

	if err := helpers.WriteJSON(w, http.StatusOK, respDTO); err != nil {
		helpers.WriteError(w, http.StatusInternalServerError, err.Error())
		return
	}
}

func (h *OrderHandler) GetReportList(w http.ResponseWriter, r *http.Request) {
	reqDTO := GetReportListRequest{}

	ctx := r.Context()

	if err := helpers.DecodeJSON(r, &reqDTO); err != nil {
		helpers.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	serviceReq := reportentry.GetListRequest{}

	switch {
	case reqDTO.UserID != nil:
		serviceReq.UserID = mo.Some(*reqDTO.UserID)
	case reqDTO.ServiceID != nil:
		serviceReq.ServiceID = mo.Some(*reqDTO.ServiceID)
	case reqDTO.OrderID != nil:
		serviceReq.OrderID = mo.Some(*reqDTO.OrderID)
	}

	serviceResp, err := h.getReportListService.GetList(ctx, serviceReq)
	if err != nil {
		code, msg := mapErr(err)
		helpers.WriteError(w, code, msg)
		return
	}

	respDTO := ReportList{
		Entries: serviceResp.Entries,
	}

	if err := helpers.WriteJSON(w, http.StatusOK, respDTO); err != nil {
		helpers.WriteError(w, http.StatusInternalServerError, err.Error())
		return
	}
}
