package userbalance

import (
	"balance-service/internal/domain"
	"balance-service/internal/domain/entities"
	"balance-service/internal/domain/repository"
	"context"
)

type ChangeRequest struct {
	UserID string
	Value  float64
}

type ChangeResponse struct {
	UserID  string
	Balance float64
}

type ChangeService struct {
	repo repository.UserBalanceRepo
}

func NewChangeService(repo repository.UserBalanceRepo) *ChangeService {
	return &ChangeService{
		repo: repo,
	}
}

func (s *ChangeService) Change(ctx context.Context, req ChangeRequest) (ChangeResponse, error) {
	if req.Value == 0 {
		return ChangeResponse{}, domain.ErrInvalidValue
	}

	filter := entities.UserChangeFilter{
		UserID: req.UserID,
	}

	currentBalance, err := s.repo.Get(ctx, filter)
	if err != nil {
		if err == domain.ErrUserBalanceNotFound {
			balance, err := s.repo.Create(ctx, entities.UserChangeAttrs{
				UserID: req.UserID,
				Value:  req.Value,
			})
			if err != nil {
				return ChangeResponse{}, err
			}
			return ChangeResponse{
				UserID:  balance.UserID,
				Balance: balance.Balance,
			}, nil
		}
		return ChangeResponse{}, err
	}

	newBalance, err := s.repo.Update(ctx, entities.UserChangeAttrs{
		UserID: req.UserID,
		Value:  req.Value + currentBalance.Balance,
	})
	if err != nil {
		return ChangeResponse{}, err
	}
	return ChangeResponse{
		UserID:  newBalance.UserID,
		Balance: newBalance.Balance,
	}, nil
}
