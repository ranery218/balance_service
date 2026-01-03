package finishorder

import (
	"balance-service/internal/domain"
	"balance-service/internal/domain/repository"
	reportentry "balance-service/internal/usecases/report_entry"
	serviceentry "balance-service/internal/usecases/service_entry"
	"context"
)

type FinishOrderRequest struct {
	UserID    string
	ServiceID string
	OrderID   string
}

type FinishOrderResponse struct {
	UserID    string
	ServiceID string
	OrderID   string
	Cost      float64
}

type TxManager interface {
	WithinTx(ctx context.Context, fn func(ctx context.Context) error) error
}

type FinishOrderService struct {
	tx               TxManager
	serviceEntryRepo repository.ServiceEntryRepo
	orderEntryRepo   repository.ReportEntryRepo
}

func NewFinishOrderService(
	tx TxManager,
	serviceEntryRepo repository.ServiceEntryRepo,
	orderEntryRepo repository.ReportEntryRepo,
) *FinishOrderService {
	return &FinishOrderService{
		tx:               tx,
		serviceEntryRepo: serviceEntryRepo,
		orderEntryRepo:   orderEntryRepo,
	}
}

func (s *FinishOrderService) FinishOrder(ctx context.Context, req FinishOrderRequest) (FinishOrderResponse, error) {
	if req.UserID == "" || req.ServiceID == "" || req.OrderID == "" {
		return FinishOrderResponse{}, domain.ErrInvalidRequest
	}

	resp := FinishOrderResponse{}

	if err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		userID := req.UserID
		serviceID := req.ServiceID
		orderID := req.OrderID

		getServiceEntryService := serviceentry.NewGetService(s.serviceEntryRepo)
		deleteServiceEntryService := serviceentry.NewDeleteService(s.serviceEntryRepo)
		createOrderEntryService := reportentry.NewCreateService(s.orderEntryRepo)

		entry, err := getServiceEntryService.Get(ctx, serviceentry.GetRequest{
			UserID:    userID,
			ServiceID: serviceID,
			OrderID:   orderID,
		})
		if err != nil {
			return err
		}

		err = deleteServiceEntryService.Delete(ctx, serviceentry.DeleteRequest{
			UserID:    userID,
			ServiceID: serviceID,
			OrderID:   orderID,
		})
		if err != nil {
			return err
		}

		_, err = createOrderEntryService.Create(ctx, reportentry.CreateRequest{
			UserID:    userID,
			ServiceID: serviceID,
			OrderID:   orderID,
			Cost:      entry.Cost,
		})
		if err != nil {
			return err
		}

		resp = FinishOrderResponse{
			UserID:    userID,
			ServiceID: serviceID,
			OrderID:   orderID,
			Cost:      entry.Cost,
		}
		return nil
	}); err != nil {
		return FinishOrderResponse{}, err
	}

	return resp, nil
}
