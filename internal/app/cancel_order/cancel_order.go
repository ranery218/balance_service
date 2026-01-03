package cancelorder

import (
	"balance-service/internal/domain"
	"balance-service/internal/domain/repository"
	serviceentry "balance-service/internal/usecases/service_entry"
	userbalance "balance-service/internal/usecases/user_balance"
	"context"
)

type CancelOrderRequest struct {
	UserID    string
	ServiceID string
	OrderID   string
}

type CancelOrderResponse struct {
	UserID  string
	Balance float64
}

type TxManager interface {
	WithinTx(ctx context.Context, fn func(ctx context.Context) error) error
}

type CancelOrderService struct {
	tx               TxManager
	userBalanceRepo  repository.UserBalanceRepo
	serviceEntryRepo repository.ServiceEntryRepo
}

func NewCancelOrderService(tx TxManager, userBalanceRepo repository.UserBalanceRepo, serviceEntryRepo repository.ServiceEntryRepo) *CancelOrderService {
	return &CancelOrderService{
		tx:               tx,
		userBalanceRepo:  userBalanceRepo,
		serviceEntryRepo: serviceEntryRepo,
	}
}

func (s *CancelOrderService) CancelOrder(ctx context.Context, req CancelOrderRequest) (CancelOrderResponse, error) {
	if req.UserID == "" || req.ServiceID == "" || req.OrderID == "" {
		return CancelOrderResponse{}, domain.ErrInvalidRequest
	}

	resp := CancelOrderResponse{}

	if err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		userID := req.UserID
		serviceID := req.ServiceID
		orderID := req.OrderID

		changeService := userbalance.NewChangeService(s.userBalanceRepo)
		deleteService := serviceentry.NewDeleteService(s.serviceEntryRepo)
		getService := serviceentry.NewGetService(s.serviceEntryRepo)

		entry, err := getService.Get(ctx, serviceentry.GetRequest{
			UserID:    userID,
			ServiceID: serviceID,
			OrderID:   orderID,
		})
		if err != nil {
			return err
		}

		balance, err := changeService.Change(ctx, userbalance.ChangeRequest{
			UserID: userID,
			Value:  entry.Cost,
		})
		if err != nil {
			return err
		}

		if err := deleteService.Delete(ctx, serviceentry.DeleteRequest{
			UserID:    userID,
			ServiceID: serviceID,
			OrderID:   orderID,
		}); err != nil {
			return err
		}

		resp.UserID = userID
		resp.Balance = balance.Balance
		return nil

	}); err != nil {
		return CancelOrderResponse{}, err
	}
	return resp, nil
}
