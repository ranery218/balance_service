package reportentry

import (
	"balance-service/internal/domain"
	"balance-service/internal/domain/entities"
	"balance-service/internal/domain/repository"
	"context"
	"errors"
	"testing"
)

type mockCreateRepo struct {
	createFunc func(ctx context.Context, attrs entities.ReportEntryAttrs) (entities.ReportEntry, error)
	getListFunc func(ctx context.Context, filter entities.ReportEntryFilter) ([]entities.ReportEntry, error)
}

func (m mockCreateRepo) Create(ctx context.Context, attrs entities.ReportEntryAttrs) (entities.ReportEntry, error) {
	if m.createFunc == nil {
		return entities.ReportEntry{}, nil
	}
	return m.createFunc(ctx, attrs)
}

func (m mockCreateRepo) GetList(ctx context.Context, filter entities.ReportEntryFilter) ([]entities.ReportEntry, error) {
	if m.getListFunc == nil {
		return nil, nil
	}
	return m.getListFunc(ctx, filter)
}

var errCreateRepo = errors.New("create repo error")

func TestCreate(t *testing.T) {
	ctx := context.Background()

	tests := []struct {
		name    string
		repo    repository.ReportEntryRepo
		req     CreateRequest
		want    CreateResponse
		wantErr error
	}{
		{
			name: "success",
			repo: mockCreateRepo{
				createFunc: func(ctx context.Context, attrs entities.ReportEntryAttrs) (entities.ReportEntry, error) {
					return entities.ReportEntry{
						UserID:    attrs.UserID,
						ServiceID: attrs.ServiceID,
						OrderID:   attrs.OrderID,
						Cost:      attrs.Cost,
					}, nil
				},
			},
			req: CreateRequest{
				UserID:    "u1",
				ServiceID: "s1",
				OrderID:   "o1",
				Cost:      100,
			},
			want: CreateResponse{
				UserID:    "u1",
				ServiceID: "s1",
				OrderID:   "o1",
				Cost:      100,
			},
			wantErr: nil,
		},
		{
			name: "invalid cost",
			repo: mockCreateRepo{},
			req: CreateRequest{
				UserID:    "u2",
				ServiceID: "s2",
				OrderID:   "o2",
				Cost:      -10,
			},
			want:    CreateResponse{},
			wantErr: domain.ErrInvalidCost,
		},
		{
			name: "repo error",
			repo: mockCreateRepo{
				createFunc: func(ctx context.Context, attrs entities.ReportEntryAttrs) (entities.ReportEntry, error) {
					return entities.ReportEntry{}, errCreateRepo
				},
			},
			req: CreateRequest{
				UserID:    "u3",
				ServiceID: "s3",
				OrderID:   "o3",
				Cost:      50,
			},
			want:    CreateResponse{},
			wantErr: errCreateRepo,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := NewCreateService(tt.repo)
			got, err := s.Create(ctx, tt.req)
			if err != tt.wantErr {
				t.Fatalf("Create() error = %v, wantErr %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Fatalf("Create() got = %v, want %v", got, tt.want)
			}
		})
	}
}
