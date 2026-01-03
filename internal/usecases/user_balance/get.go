package userbalance

import (
	"balance-service/internal/domain"
	"balance-service/internal/domain/entities"
	"balance-service/internal/domain/repository"
	"context"
)

type GetRequest struct {
	UserID string
}

type GetResponse struct {
	UserID  string
	Balance float64
}

type GetService struct {
	repo repository.UserBalanceRepo
}

func NewGetService(repo repository.UserBalanceRepo) *GetService {
	return &GetService{
		repo: repo,
	}
}

func (s *GetService) Get(ctx context.Context, req GetRequest) (GetResponse, error) {
	filter := entities.UserChangeFilter{
		UserID: req.UserID,
	}

	balance, err := s.repo.Get(ctx, filter)
	if err != nil {
		if err == domain.ErrUserBalanceNotFound {
			return GetResponse{UserID: req.UserID, Balance: 0}, nil
		}
		return GetResponse{}, err
	}
	return GetResponse{
		UserID:  balance.UserID,
		Balance: balance.Balance,
	}, nil
}
