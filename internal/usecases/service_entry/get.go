package serviceentry

import (
	"balance-service/internal/domain/entities"
	"balance-service/internal/domain/repository"
	"context"

	"github.com/samber/mo"
)

type GetRequest struct {
	UserID    string
	ServiceID string
	OrderID   string
}

type GetResponse struct {
	UserID    string
	ServiceID string
	OrderID   string
	Cost      float64
}

type GetService struct {
	repo repository.ServiceEntryRepo
}

func NewGetService(repo repository.ServiceEntryRepo) *GetService {
	return &GetService{
		repo: repo,
	}
}

func (s *GetService) Get(ctx context.Context, req GetRequest) (GetResponse, error) {
	filter := entities.ServiceEntryFilter{
		UserID:    mo.Some(req.UserID),
		ServiceID: mo.Some(req.ServiceID),
		OrderID:   mo.Some(req.OrderID),
	}

	entry, err := s.repo.Get(ctx, filter)
	if err != nil {
		return GetResponse{}, err
	}
	return GetResponse{
		UserID:    entry.UserID,
		ServiceID: entry.ServiceID,
		OrderID:   entry.OrderID,
		Cost:      entry.Cost,
	}, nil
}
