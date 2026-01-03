package userbalance

import (
	"balance-service/internal/domain"
	"balance-service/internal/domain/entities"
	"balance-service/internal/domain/repository"
	"context"
	"testing"
)

type mockChangeRepo struct {
	create func(ctx context.Context, attrs entities.UserChangeAttrs) (entities.UserBalance, error)
	update func(ctx context.Context, attrs entities.UserChangeAttrs) (entities.UserBalance, error)
	get    func(ctx context.Context, filter entities.UserChangeFilter) (entities.UserBalance, error)
}

func (m mockChangeRepo) Create(ctx context.Context, attrs entities.UserChangeAttrs) (entities.UserBalance, error) {
	if m.create == nil {
		return entities.UserBalance{}, nil
	}
	return m.create(ctx, attrs)
}

func (m mockChangeRepo) Update(ctx context.Context, attrs entities.UserChangeAttrs) (entities.UserBalance, error) {
	if m.update == nil {
		return entities.UserBalance{}, nil
	}
	return m.update(ctx, attrs)
}

func (m mockChangeRepo) Get(ctx context.Context, filter entities.UserChangeFilter) (entities.UserBalance, error) {
	if m.get == nil {
		return entities.UserBalance{}, nil
	}
	return m.get(ctx, filter)
}

func TestChange(t *testing.T) {
	ctx := context.Background()

	tests := []struct {
		name    string
		repo    repository.UserBalanceRepo
		req     ChangeRequest
		want    ChangeResponse
		wantErr error
	}{
		{
			name: "update success (top up)",
			repo: mockChangeRepo{
				create: func(ctx context.Context, attrs entities.UserChangeAttrs) (entities.UserBalance, error) {
					return entities.UserBalance{}, domain.ErrUserBalanceAlreadyExists
				},
				update: func(ctx context.Context, attrs entities.UserChangeAttrs) (entities.UserBalance, error) {
					return entities.UserBalance{
						UserID:  "123",
						Balance: 200,
					}, nil
				},
			},
			req: ChangeRequest{
				UserID: "123",
				Value:  100,
			},
			want: ChangeResponse{
				UserID:  "123",
				Balance: 200,
			},
			wantErr: nil,
		},
		{
			name: "create success",
			repo: mockChangeRepo{
				create: func(ctx context.Context, attrs entities.UserChangeAttrs) (entities.UserBalance, error) {
					return entities.UserBalance{
						UserID:  "123",
						Balance: 100,
					}, nil
				},
				update: func(ctx context.Context, attrs entities.UserChangeAttrs) (entities.UserBalance, error) {
					return entities.UserBalance{}, domain.ErrUserBalanceNotFound
				},
			},
			req: ChangeRequest{
				UserID: "123",
				Value:  100,
			},
			want: ChangeResponse{
				UserID:  "123",
				Balance: 100,
			},
			wantErr: nil,
		},
		{
			name: "withdraw success (negative value)",
			repo: mockChangeRepo{
				create: func(ctx context.Context, attrs entities.UserChangeAttrs) (entities.UserBalance, error) {
					return entities.UserBalance{}, domain.ErrUserBalanceAlreadyExists
				},
				update: func(ctx context.Context, attrs entities.UserChangeAttrs) (entities.UserBalance, error) {
					return entities.UserBalance{
						UserID:  attrs.UserID,
						Balance: 150,
					}, nil
				},
			},
			req: ChangeRequest{
				UserID: "123",
				Value:  -50,
			},
			want: ChangeResponse{
				UserID:  "123",
				Balance: 150,
			},
			wantErr: nil,
		},
		{
			name: "invalid value",
			repo: mockChangeRepo{},
			req: ChangeRequest{
				UserID: "123",
				Value:  0,
			},
			want:    ChangeResponse{},
			wantErr: domain.ErrInvalidValue,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := NewChangeService(tt.repo)
			got, err := s.Change(ctx, tt.req)
			if err != tt.wantErr {
				t.Errorf("Change() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got.UserID != tt.want.UserID {
				t.Errorf("Change() got.UserID = %v, want %v", got.UserID, tt.want.UserID)
			}
			if got.Balance != tt.want.Balance {
				t.Errorf("Change() got.Balance = %v, want %v", got.Balance, tt.want.Balance)
			}
		})
	}
}
