package repository

import (
	"balance-service/internal/domain/entities"
	"context"
)

type ServiceEntryRepo interface {
	Create(ctx context.Context, attrs entities.ServiceEntryAttrs) (entities.ServiceEntry, error)
	Get(ctx context.Context, filter entities.ServiceEntryFilter) (entities.ServiceEntry, error)
	Delete(ctx context.Context, filter entities.ServiceEntryFilter) error
}
