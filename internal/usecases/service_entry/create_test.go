package serviceentry

import (
	"balance-service/internal/domain"
	"balance-service/internal/domain/entities"
	"balance-service/internal/domain/repository"
	"context"
	"errors"
	"testing"
)

type MockCreateRepo struct {
	CreateFunc func(ctx context.Context, attrs entities.ServiceEntryAttrs) (entities.ServiceEntry, error)
	GetFunc    func(ctx context.Context, filter entities.ServiceEntryFilter) (entities.ServiceEntry, error)
	DeleteFunc func(ctx context.Context, filter entities.ServiceEntryFilter) error
}

func (m MockCreateRepo) Create(ctx context.Context, attrs entities.ServiceEntryAttrs) (entities.ServiceEntry, error) {
	if m.CreateFunc == nil {
		return entities.ServiceEntry{}, nil
	}
	return m.CreateFunc(ctx, attrs)
}

func (m MockCreateRepo) Get(ctx context.Context, filter entities.ServiceEntryFilter) (entities.ServiceEntry, error) {
	if m.GetFunc == nil {
		return entities.ServiceEntry{}, nil
	}
	return m.GetFunc(ctx, filter)
}

func (m MockCreateRepo) Delete(ctx context.Context, filter entities.ServiceEntryFilter) error {
	if m.DeleteFunc == nil {
		return nil
	}
	return m.DeleteFunc(ctx, filter)
}

var errSomeRepoErr = errors.New("some repo error")

func TestCreate(t *testing.T) {
	ctx := context.Background()

	tests := []struct {
		name    string
		repo    repository.ServiceEntryRepo
		req     CreateRequest
		want    CreateResponse
		wantErr error
	}{
		{
			name: "success",
			repo: MockCreateRepo{
				CreateFunc: func(ctx context.Context, attrs entities.ServiceEntryAttrs) (entities.ServiceEntry, error) {
					return entities.ServiceEntry{
						UserID:    attrs.UserID,
						ServiceID: attrs.ServiceID,
						OrderID:   attrs.OrderID,
						Cost:      attrs.Cost,
					}, nil
				},
			},
			req: CreateRequest{
				UserID:    "123",
				ServiceID: "456",
				OrderID:   "789",
				Cost:      100,
			},
			want: CreateResponse{
				UserID:    "123",
				ServiceID: "456",
				OrderID:   "789",
				Cost:      100,
			},
			wantErr: nil,
		},
		{
			name: "invalid cost",
			repo: MockCreateRepo{},
			req: CreateRequest{
				UserID:    "123",
				ServiceID: "456",
				OrderID:   "789",
				Cost:      -100,
			},
			want:    CreateResponse{},
			wantErr: domain.ErrInvalidCost,
		},
		{
			name: "repo error",
			repo: MockCreateRepo{
				CreateFunc: func(ctx context.Context, attrs entities.ServiceEntryAttrs) (entities.ServiceEntry, error) {
					return entities.ServiceEntry{}, errSomeRepoErr
				},
			},
			req: CreateRequest{
				UserID:    "123",
				ServiceID: "456",
				OrderID:   "789",
				Cost:      100,
			},
			want:    CreateResponse{},
			wantErr: errSomeRepoErr,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := NewCreateService(tt.repo)
			got, err := s.Create(ctx, tt.req)
			if err != tt.wantErr {
				t.Errorf("Create() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("Create() got = %v, want %v", got, tt.want)
			}
		})
	}
}
