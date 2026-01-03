package repository

import (
	"balance-service/internal/domain/entities"
	"context"
)

type ReportEntryRepo interface {
	Create(ctx context.Context, attrs entities.ReportEntryAttrs) (entities.ReportEntry, error)
	GetList(ctx context.Context, filter entities.ReportEntryFilter) ([]entities.ReportEntry, error)
}
