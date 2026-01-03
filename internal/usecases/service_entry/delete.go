package serviceentry

import (
	"balance-service/internal/domain/entities"
	"balance-service/internal/domain/repository"
	"context"

	"github.com/samber/mo"
)

type DeleteRequest struct {
	UserID    string
	ServiceID string
	OrderID   string
}

type DeleteService struct {
	repo repository.ServiceEntryRepo
}

func NewDeleteService(repo repository.ServiceEntryRepo) *DeleteService {
	return &DeleteService{
		repo: repo,
	}
}

func (s *DeleteService) Delete(ctx context.Context, req DeleteRequest) error {
	filter := entities.ServiceEntryFilter{
		UserID:    mo.Some(req.UserID),
		ServiceID: mo.Some(req.ServiceID),
		OrderID:   mo.Some(req.OrderID),
	}
	return s.repo.Delete(ctx, filter)
}
