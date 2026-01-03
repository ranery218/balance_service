package reportentry

import (
	"balance-service/internal/domain/entities"
	"balance-service/internal/domain/repository"
	"context"
	"sort"

	"github.com/samber/mo"
)

type GetListRequest struct {
	UserID    mo.Option[string]
	ServiceID mo.Option[string]
	OrderID   mo.Option[string]
}

type GetListResponse struct {
	Entries []entities.ReportEntry
}

type GetListService struct {
	repo repository.ReportEntryRepo
}

func NewGetListService(repo repository.ReportEntryRepo) *GetListService {
	return &GetListService{
		repo: repo,
	}
}

func (s *GetListService) GetList(ctx context.Context, req GetListRequest) (GetListResponse, error) {
	filter := entities.ReportEntryFilter{
		UserID:    req.UserID,
		ServiceID: req.ServiceID,
		OrderID:   req.OrderID,
	}
	entries, err := s.repo.GetList(ctx, filter)
	if err != nil {
		return GetListResponse{}, err
	}
	sort.Slice(entries, func(i, j int) bool {
		a, b := entries[i], entries[j]
		if a.UserID != b.UserID {
			return a.UserID < b.UserID
		}
		if a.OrderID != b.OrderID {
			return a.OrderID < b.OrderID
		}
		return a.ServiceID < b.ServiceID
	})

	return GetListResponse{Entries: entries}, nil
}
