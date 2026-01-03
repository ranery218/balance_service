package reportentry

import (
	"balance-service/internal/domain/entities"
	"balance-service/internal/domain/repository"
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/samber/mo"
)

type mockGetListRepo struct {
	getListFunc func(ctx context.Context, filter entities.ReportEntryFilter) ([]entities.ReportEntry, error)
	createFunc  func(ctx context.Context, attrs entities.ReportEntryAttrs) (entities.ReportEntry, error)
}

func (m mockGetListRepo) GetList(ctx context.Context, filter entities.ReportEntryFilter) ([]entities.ReportEntry, error) {
	if m.getListFunc == nil {
		return nil, nil
	}
	return m.getListFunc(ctx, filter)
}

func (m mockGetListRepo) Create(ctx context.Context, attrs entities.ReportEntryAttrs) (entities.ReportEntry, error) {
	if m.createFunc == nil {
		return entities.ReportEntry{}, nil
	}
	return m.createFunc(ctx, attrs)
}

var errGetListRepo = errors.New("get list repo error")

func TestGetList(t *testing.T) {
	ctx := context.Background()

	tests := []struct {
		name    string
		repo    repository.ReportEntryRepo
		req     GetListRequest
		want    GetListResponse
		wantErr error
	}{
		{
			name: "success with sorting",
			repo: mockGetListRepo{
				getListFunc: func(ctx context.Context, filter entities.ReportEntryFilter) ([]entities.ReportEntry, error) {
					return []entities.ReportEntry{
						{UserID: "u2", OrderID: "o1", ServiceID: "s2", Cost: 20},
						{UserID: "u1", OrderID: "o2", ServiceID: "s1", Cost: 10},
						{UserID: "u1", OrderID: "o1", ServiceID: "s2", Cost: 15},
						{UserID: "u1", OrderID: "o1", ServiceID: "s1", Cost: 5},
					}, nil
				},
			},
			req: GetListRequest{
			},
			want: GetListResponse{
				Entries: []entities.ReportEntry{
					{UserID: "u1", OrderID: "o1", ServiceID: "s1", Cost: 5},
					{UserID: "u1", OrderID: "o1", ServiceID: "s2", Cost: 15},
					{UserID: "u1", OrderID: "o2", ServiceID: "s1", Cost: 10},
					{UserID: "u2", OrderID: "o1", ServiceID: "s2", Cost: 20},
				},
			},
			wantErr: nil,
		},
		{
			name: "repo error",
			repo: mockGetListRepo{
				getListFunc: func(ctx context.Context, filter entities.ReportEntryFilter) ([]entities.ReportEntry, error) {
					return nil, errGetListRepo
				},
			},
			req: GetListRequest{
				UserID:    mo.Some("u1"),
			},
			want:    GetListResponse{},
			wantErr: errGetListRepo,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := NewGetListService(tt.repo)
			got, err := s.GetList(ctx, tt.req)
			if err != tt.wantErr {
				t.Fatalf("GetList() error = %v, wantErr %v", err, tt.wantErr)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("GetList() got = %+v, want %+v", got, tt.want)
			}
		})
	}
}
