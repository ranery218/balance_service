package makeorder

import (
	"balance-service/internal/domain"
	"balance-service/internal/domain/repository"
	serviceentry "balance-service/internal/usecases/service_entry"
	userbalance "balance-service/internal/usecases/user_balance"
	"context"
)

type MakeOrderRequest struct {
	UserID    string
	ServiceID string
	OrderID   string
	Cost      float64
}

type MakeOrderResponse struct {
	UserID  string
	Balance float64
}

type TxManager interface {
	WithinTx(ctx context.Context, fn func(ctx context.Context) error) error
}

type MakeOrderService struct {
	tx               TxManager
	userBalanceRepo  repository.UserBalanceRepo
	serviceEntryRepo repository.ServiceEntryRepo
}

func NewMakeOrderService(tx TxManager, userBalanceRepo repository.UserBalanceRepo, serviceEntryRepo repository.ServiceEntryRepo) *MakeOrderService {
	return &MakeOrderService{
		tx:               tx,
		userBalanceRepo:  userBalanceRepo,
		serviceEntryRepo: serviceEntryRepo,
	}
}

func (s *MakeOrderService) MakeOrder(ctx context.Context, req MakeOrderRequest) (MakeOrderResponse, error) {
	if req.UserID == "" || req.ServiceID == "" || req.OrderID == "" {
		return MakeOrderResponse{}, domain.ErrInvalidRequest
	}

	if req.Cost <= 0 {
		return MakeOrderResponse{}, domain.ErrInvalidCost
	}

	resp := MakeOrderResponse{}

	if err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		userID := req.UserID
		serviceID := req.ServiceID
		orderID := req.OrderID
		cost := req.Cost

		getBalanceService := userbalance.NewGetService(s.userBalanceRepo)
		changeService := userbalance.NewChangeService(s.userBalanceRepo)
		createService := serviceentry.NewCreateService(s.serviceEntryRepo)

		currentBalance, err := getBalanceService.Get(ctx, userbalance.GetRequest{
			UserID: userID,
		})
		if err != nil {
			return err
		}

		if currentBalance.Balance < cost {
			return domain.ErrNotEnoughBalance
		}

		newBalance, err := changeService.Change(ctx, userbalance.ChangeRequest{
			UserID: userID,
			Value:  -cost,
		})
		if err != nil {
			return err
		}

		_, err = createService.Create(ctx, serviceentry.CreateRequest{
			UserID:    userID,
			ServiceID: serviceID,
			OrderID:   orderID,
			Cost:      cost,
		})
		if err != nil {
			return err
		}

		resp.UserID = newBalance.UserID
		resp.Balance = newBalance.Balance

		return nil
	}); err != nil {
		return MakeOrderResponse{}, err
	}

	return resp, nil
}
