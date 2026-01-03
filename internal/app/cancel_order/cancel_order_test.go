package cancelorder

import (
	"balance-service/internal/domain"
	"balance-service/internal/domain/entities"
	"balance-service/internal/domain/repository"
	"context"
	"errors"
	"testing"
)

var (
	errGetEntry   = errors.New("get entry error")
	errChangeBack = errors.New("change back error")
	errDelete     = errors.New("delete error")
)

type mockTxManager struct {
	called bool
	err    error
}

type mockUserBalanceRepo struct {
	create func(ctx context.Context, attrs entities.UserChangeAttrs) (entities.UserBalance, error)
	update func(ctx context.Context, attrs entities.UserChangeAttrs) (entities.UserBalance, error)
	get    func(ctx context.Context, filter entities.UserChangeFilter) (entities.UserBalance, error)
}

func (m mockUserBalanceRepo) Create(ctx context.Context, attrs entities.UserChangeAttrs) (entities.UserBalance, error) {
	if m.create == nil {
		return entities.UserBalance{}, nil
	}
	return m.create(ctx, attrs)
}

func (m mockUserBalanceRepo) Update(ctx context.Context, attrs entities.UserChangeAttrs) (entities.UserBalance, error) {
	if m.update == nil {
		return entities.UserBalance{}, nil
	}
	return m.update(ctx, attrs)
}

func (m mockUserBalanceRepo) Get(ctx context.Context, filter entities.UserChangeFilter) (entities.UserBalance, error) {
	if m.get == nil {
		return entities.UserBalance{}, nil
	}
	return m.get(ctx, filter)
}

type mockServiceEntryRepo struct {
	create func(ctx context.Context, attrs entities.ServiceEntryAttrs) (entities.ServiceEntry, error)
	get    func(ctx context.Context, filter entities.ServiceEntryFilter) (entities.ServiceEntry, error)
	delete func(ctx context.Context, filter entities.ServiceEntryFilter) error
}

func (m mockServiceEntryRepo) Create(ctx context.Context, attrs entities.ServiceEntryAttrs) (entities.ServiceEntry, error) {
	if m.create == nil {
		return entities.ServiceEntry{}, nil
	}
	return m.create(ctx, attrs)
}

func (m mockServiceEntryRepo) Get(ctx context.Context, filter entities.ServiceEntryFilter) (entities.ServiceEntry, error) {
	if m.get == nil {
		return entities.ServiceEntry{}, nil
	}
	return m.get(ctx, filter)
}

func (m mockServiceEntryRepo) Delete(ctx context.Context, filter entities.ServiceEntryFilter) error {
	if m.delete == nil {
		return nil
	}
	return m.delete(ctx, filter)
}

func (m *mockTxManager) WithinTx(ctx context.Context, fn func(ctx context.Context) error) error {
	m.called = true
	if m.err != nil {
		return m.err
	}
	return fn(ctx)
}

func TestCancelOrder(t *testing.T) {
	ctx := context.Background()

	tests := []struct {
		name       string
		tx         *mockTxManager
		userRepo   repository.UserBalanceRepo
		entryRepo  repository.ServiceEntryRepo
		req        CancelOrderRequest
		want       CancelOrderResponse
		wantErr    error
		wantTxCall bool
	}{
		{
			name: "success",
			tx:   &mockTxManager{},
			entryRepo: mockServiceEntryRepo{
				get: func(ctx context.Context, filter entities.ServiceEntryFilter) (entities.ServiceEntry, error) {
					return entities.ServiceEntry{
						UserID:    filter.UserID.MustGet(),
						ServiceID: filter.ServiceID.MustGet(),
						OrderID:   filter.OrderID.MustGet(),
						Cost:      20,
					}, nil
				},
				delete: func(ctx context.Context, filter entities.ServiceEntryFilter) error {
					return nil
				},
			},
			userRepo: mockUserBalanceRepo{
				update: func(ctx context.Context, attrs entities.UserChangeAttrs) (entities.UserBalance, error) {
					return entities.UserBalance{UserID: attrs.UserID, Balance: 120}, nil
				},
			},
			req: CancelOrderRequest{
				UserID:    "u1",
				ServiceID: "s1",
				OrderID:   "o1",
			},
			want:       CancelOrderResponse{UserID: "u1", Balance: 120},
			wantErr:    nil,
			wantTxCall: true,
		},
		{
			name:       "invalid request",
			tx:         &mockTxManager{},
			req:        CancelOrderRequest{UserID: "", ServiceID: "s1", OrderID: "o1"},
			want:       CancelOrderResponse{},
			wantErr:    domain.ErrInvalidRequest,
			wantTxCall: false,
		},
		{
			name: "get entry error",
			tx:   &mockTxManager{},
			entryRepo: mockServiceEntryRepo{
				get: func(ctx context.Context, filter entities.ServiceEntryFilter) (entities.ServiceEntry, error) {
					return entities.ServiceEntry{}, errGetEntry
				},
			},
			userRepo:   mockUserBalanceRepo{},
			req:        CancelOrderRequest{UserID: "u1", ServiceID: "s1", OrderID: "o1"},
			want:       CancelOrderResponse{},
			wantErr:    errGetEntry,
			wantTxCall: true,
		},
		{
			name: "change error",
			tx:   &mockTxManager{},
			entryRepo: mockServiceEntryRepo{
				get: func(ctx context.Context, filter entities.ServiceEntryFilter) (entities.ServiceEntry, error) {
					return entities.ServiceEntry{UserID: "u1", ServiceID: "s1", OrderID: "o1", Cost: 20}, nil
				},
			},
			userRepo: mockUserBalanceRepo{
				update: func(ctx context.Context, attrs entities.UserChangeAttrs) (entities.UserBalance, error) {
					return entities.UserBalance{}, errChangeBack
				},
			},
			req:        CancelOrderRequest{UserID: "u1", ServiceID: "s1", OrderID: "o1"},
			want:       CancelOrderResponse{},
			wantErr:    errChangeBack,
			wantTxCall: true,
		},
		{
			name: "delete error",
			tx:   &mockTxManager{},
			entryRepo: mockServiceEntryRepo{
				get: func(ctx context.Context, filter entities.ServiceEntryFilter) (entities.ServiceEntry, error) {
					return entities.ServiceEntry{UserID: "u1", ServiceID: "s1", OrderID: "o1", Cost: 20}, nil
				},
				delete: func(ctx context.Context, filter entities.ServiceEntryFilter) error {
					return errDelete
				},
			},
			userRepo: mockUserBalanceRepo{
				update: func(ctx context.Context, attrs entities.UserChangeAttrs) (entities.UserBalance, error) {
					return entities.UserBalance{UserID: "u1", Balance: 120}, nil
				},
			},
			req:        CancelOrderRequest{UserID: "u1", ServiceID: "s1", OrderID: "o1"},
			want:       CancelOrderResponse{},
			wantErr:    errDelete,
			wantTxCall: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := NewCancelOrderService(tt.tx, tt.userRepo, tt.entryRepo)
			got, err := svc.CancelOrder(ctx, tt.req)

			if err != tt.wantErr {
				t.Fatalf("CancelOrder() error = %v, want %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Fatalf("CancelOrder() got = %+v, want %+v", got, tt.want)
			}
			if tt.tx.called != tt.wantTxCall {
				t.Fatalf("WithinTx called = %v, want %v", tt.tx.called, tt.wantTxCall)
			}
		})
	}
}
