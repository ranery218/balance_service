package userbalancehttp

import (
	"balance-service/internal/domain"
	"balance-service/internal/transport/http/helpers"
	userbalance "balance-service/internal/usecases/user_balance"
	"errors"
	"net/http"

	"github.com/go-chi/chi"
)

type UserBalanceHandler struct {
	AddingService *userbalance.ChangeService
	GetService    *userbalance.GetService
}

func NewUserBalanceHandler(addingService *userbalance.ChangeService, getService *userbalance.GetService) *UserBalanceHandler {
	return &UserBalanceHandler{
		AddingService: addingService,
		GetService:    getService,
	}
}

func mapErr(err error) (int, string) {
	switch {
	case errors.Is(err, domain.ErrInvalidValue):
		return http.StatusBadRequest, err.Error()
	default:
		return http.StatusInternalServerError, "Internal server error"
	}
}

func (h *UserBalanceHandler) Add(w http.ResponseWriter, r *http.Request) {
	reqDTO := AddingRequest{}

	ctx := r.Context()

	if err := helpers.DecodeJSON(r, &reqDTO); err != nil {
		helpers.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	serviceReq := userbalance.ChangeRequest{
		UserID: reqDTO.UserID,
		Value:  reqDTO.Value,
	}

	serviceResp, err := h.AddingService.Change(ctx, serviceReq)
	if err != nil {
		code, msg := mapErr(err)
		helpers.WriteError(w, code, msg)
		return
	}

	respDTO := UserBalance{
		UserID:  serviceResp.UserID,
		Balance: serviceResp.Balance,
	}

	if err := helpers.WriteJSON(w, http.StatusOK, respDTO); err != nil {
		helpers.WriteError(w, http.StatusInternalServerError, err.Error())
		return
	}
}

func (h *UserBalanceHandler) Get(w http.ResponseWriter, r *http.Request) {
	userID := chi.URLParam(r, "user_id")

	ctx := r.Context()

	serviceReq := userbalance.GetRequest{
		UserID: userID,
	}

	serviceResp, err := h.GetService.Get(ctx, serviceReq)
	if err != nil {
		code, msg := mapErr(err)
		helpers.WriteError(w, code, msg)
		return
	}

	respDTO := UserBalance{
		UserID:  serviceResp.UserID,
		Balance: serviceResp.Balance,
	}

	if err := helpers.WriteJSON(w, http.StatusOK, respDTO); err != nil {
		helpers.WriteError(w, http.StatusInternalServerError, err.Error())
		return
	}
}