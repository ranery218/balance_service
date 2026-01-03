package serviceentry

import (
	"balance-service/internal/domain"
	"balance-service/internal/domain/entities"
	"balance-service/internal/domain/repository"
	"context"
)

type CreateRequest struct {
	UserID    string
	ServiceID string
	OrderID   string
	Cost      float64
}

type CreateResponse struct {
	UserID    string
	ServiceID string
	OrderID   string
	Cost      float64
}

type CreateService struct {
	repo repository.ServiceEntryRepo
}

func NewCreateService(repo repository.ServiceEntryRepo) *CreateService {
	return &CreateService{
		repo: repo,
	}
}

func (s *CreateService) Create(ctx context.Context, req CreateRequest) (CreateResponse, error) {
	if req.Cost <= 0 {
		return CreateResponse{}, domain.ErrInvalidCost
	}

	attrs := entities.ServiceEntryAttrs{
		UserID:    req.UserID,
		ServiceID: req.ServiceID,
		OrderID:   req.OrderID,
		Cost:      req.Cost,
	}
	entry, err := s.repo.Create(ctx, attrs)
	if err != nil {
		return CreateResponse{}, err
	}
	return CreateResponse{
		UserID:    entry.UserID,
		ServiceID: entry.ServiceID,
		OrderID:   entry.OrderID,
		Cost:      entry.Cost,
	}, nil
}
