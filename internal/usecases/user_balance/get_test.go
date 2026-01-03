package userbalance

import (
	"balance-service/internal/domain"
	"balance-service/internal/domain/entities"
	"balance-service/internal/domain/repository"
	"context"
	"errors"
	"testing"
)

type mockGetRepo struct {
	create func(ctx context.Context, attrs entities.UserChangeAttrs) (entities.UserBalance, error)
	update func(ctx context.Context, attrs entities.UserChangeAttrs) (entities.UserBalance, error)
	get func(ctx context.Context, filter entities.UserChangeFilter) (entities.UserBalance, error)
}

func (m mockGetRepo) Create(ctx context.Context, attrs entities.UserChangeAttrs) (entities.UserBalance, error) {
	if m.create == nil {
		return entities.UserBalance{}, nil
	}
	return m.create(ctx, attrs)
}

func (m mockGetRepo) Update(ctx context.Context, attrs entities.UserChangeAttrs) (entities.UserBalance, error) {
	if m.update == nil {
		return entities.UserBalance{}, nil
	}
	return m.update(ctx, attrs)
}

func (m mockGetRepo) Get(ctx context.Context, filter entities.UserChangeFilter) (entities.UserBalance, error) {
	if m.get == nil {
		return entities.UserBalance{}, nil
	}
	return m.get(ctx, filter)
}

var (
	errSomeRepoErr = errors.New("some repo error")
)
func TestGet(t *testing.T) {
	ctx := context.Background()

	tests := []struct {
		name    string
		repo    repository.UserBalanceRepo
		req     GetRequest
		want    GetResponse
		wantErr error
	}{
		{
			name: "success",
			repo: mockGetRepo{
				get: func(ctx context.Context, filter entities.UserChangeFilter) (entities.UserBalance, error) {
					return entities.UserBalance{
						UserID:  filter.UserID,
						Balance: 150,
					}, nil
				},
			},
			req: GetRequest{UserID: "123"},
			want: GetResponse{
				UserID:  "123",
				Balance: 150,
			},
			wantErr: nil,
		},
		{
			name: "not found",
			repo: mockGetRepo{
				get: func(ctx context.Context, filter entities.UserChangeFilter) (entities.UserBalance, error) {
					return entities.UserBalance{}, domain.ErrUserBalanceNotFound
				},
			},
			req: GetRequest{UserID: "456"},
			want: GetResponse{
				UserID:  "456",
				Balance: 0,
			},
			wantErr: domain.ErrUserBalanceNotFound,
		},
		{
			name: "repo error",
			repo: mockGetRepo{
				get: func(ctx context.Context, filter entities.UserChangeFilter) (entities.UserBalance, error) {
					return entities.UserBalance{}, errSomeRepoErr
				},
			},
			req:     GetRequest{UserID: "789"},
			want:    GetResponse{},
			wantErr: errSomeRepoErr,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := NewGetService(tt.repo)
			got, err := s.Get(ctx, tt.req)

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Get() error = %v, wantErr %v", err, tt.wantErr)
			}
			if got.UserID != tt.want.UserID {
				t.Fatalf("Get() UserID = %v, want %v", got.UserID, tt.want.UserID)
			}
			if got.Balance != tt.want.Balance {
				t.Fatalf("Get() Balance = %v, want %v", got.Balance, tt.want.Balance)
			}
		})
	}
}
