package serviceentry

import (
	"balance-service/internal/domain/entities"
	"balance-service/internal/domain/repository"
	"context"
	"errors"
	"testing"
)

type mockDeleteRepo struct {
	deleteFunc func(ctx context.Context, filter entities.ServiceEntryFilter) error
	createFunc func(ctx context.Context, attrs entities.ServiceEntryAttrs) (entities.ServiceEntry, error)
	getFunc    func(ctx context.Context, filter entities.ServiceEntryFilter) (entities.ServiceEntry, error)
}

func (m mockDeleteRepo) Delete(ctx context.Context, filter entities.ServiceEntryFilter) error {
	if m.deleteFunc == nil {
		return nil
	}
	return m.deleteFunc(ctx, filter)
}

func (m mockDeleteRepo) Create(ctx context.Context, attrs entities.ServiceEntryAttrs) (entities.ServiceEntry, error) {
	if m.createFunc == nil {
		return entities.ServiceEntry{}, nil
	}
	return m.createFunc(ctx, attrs)
}

func (m mockDeleteRepo) Get(ctx context.Context, filter entities.ServiceEntryFilter) (entities.ServiceEntry, error) {
	if m.getFunc == nil {
		return entities.ServiceEntry{}, nil
	}
	return m.getFunc(ctx, filter)
}

var errDeleteRepo = errors.New("delete repo error")

func TestDelete(t *testing.T) {
	ctx := context.Background()

	tests := []struct {
		name    string
		repo    repository.ServiceEntryRepo
		req     DeleteRequest
		wantErr error
	}{
		{
			name: "success",
			repo: mockDeleteRepo{
				deleteFunc: func(ctx context.Context, filter entities.ServiceEntryFilter) error {
					return nil
				},
			},
			req: DeleteRequest{
				UserID:    "u1",
				ServiceID: "s1",
				OrderID:   "o1",
			},
			wantErr: nil,
		},
		{
			name: "repo error",
			repo: mockDeleteRepo{
				deleteFunc: func(ctx context.Context, filter entities.ServiceEntryFilter) error {
					return errDeleteRepo
				},
			},
			req: DeleteRequest{
				UserID:    "u2",
				ServiceID: "s2",
				OrderID:   "o2",
			},
			wantErr: errDeleteRepo,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := NewDeleteService(tt.repo)
			err := s.Delete(ctx, tt.req)
			if err != tt.wantErr {
				t.Fatalf("Delete() error = %v, wantErr %v", err, tt.wantErr)
			}

		})
	}
}
