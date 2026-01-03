package repository

import (
	"balance-service/internal/domain/entities"
	"context"
)

type UserBalanceRepo interface {
	Create(ctx context.Context, attrs entities.UserChangeAttrs) (entities.UserBalance, error)
	Update(ctx context.Context, attrs entities.UserChangeAttrs) (entities.UserBalance, error)
	Get(ctx context.Context, filter entities.UserChangeFilter) (entities.UserBalance, error)
}
