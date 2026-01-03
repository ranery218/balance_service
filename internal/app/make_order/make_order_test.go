package makeorder

import (
	"balance-service/internal/domain"
	"balance-service/internal/domain/entities"
	"balance-service/internal/domain/repository"
	"context"
	"errors"
	"testing"
)

type mockTxManager struct {
	called bool
	err    error
}

func (m *mockTxManager) WithinTx(ctx context.Context, fn func(ctx context.Context) error) error {
	m.called = true
	if m.err != nil {
		return m.err
	}
	return fn(ctx)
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

var errChange = errors.New("change error")
var errCreateEntry = errors.New("create entry error")

func TestMakeOrder(t *testing.T) {
	ctx := context.Background()

	tests := []struct {
		name        string
		tx          *mockTxManager
		userRepo    repository.UserBalanceRepo
		entryRepo   repository.ServiceEntryRepo
		req         MakeOrderRequest
		want        MakeOrderResponse
		wantErr     error
		wantTxCall  bool
	}{
		{
			name: "success",
			tx:   &mockTxManager{},
			userRepo: mockUserBalanceRepo{
				update: func(ctx context.Context, attrs entities.UserChangeAttrs) (entities.UserBalance, error) {
					return entities.UserBalance{UserID: attrs.UserID, Balance: 50}, nil
				},
			},
			entryRepo: mockServiceEntryRepo{
				create: func(ctx context.Context, attrs entities.ServiceEntryAttrs) (entities.ServiceEntry, error) {
					return entities.ServiceEntry{
						UserID:    attrs.UserID,
						ServiceID: attrs.ServiceID,
						OrderID:   attrs.OrderID,
						Cost:      attrs.Cost,
					}, nil
				},
			},
			req: MakeOrderRequest{
				UserID:    "u1",
				ServiceID: "s1",
				OrderID:   "o1",
				Cost:      10,
			},
			want:       MakeOrderResponse{UserID: "u1", Balance: 50},
			wantErr:    nil,
			wantTxCall: true,
		},
		{
			name: "invalid request",
			tx:   &mockTxManager{},
			req:  MakeOrderRequest{UserID: "", ServiceID: "s1", OrderID: "o1", Cost: 10},
			want: MakeOrderResponse{},
			wantErr: domain.ErrInvalidRequest,
			wantTxCall: false,
		},
		{
			name: "invalid cost",
			tx:   &mockTxManager{},
			req:  MakeOrderRequest{UserID: "u1", ServiceID: "s1", OrderID: "o1", Cost: 0},
			want: MakeOrderResponse{},
			wantErr: domain.ErrInvalidCost,
			wantTxCall: false,
		},
		{
			name: "change error",
			tx:   &mockTxManager{},
			userRepo: mockUserBalanceRepo{
				update: func(ctx context.Context, attrs entities.UserChangeAttrs) (entities.UserBalance, error) {
					return entities.UserBalance{}, errChange
				},
			},
			entryRepo: mockServiceEntryRepo{},
			req: MakeOrderRequest{
				UserID:    "u1",
				ServiceID: "s1",
				OrderID:   "o1",
				Cost:      10,
			},
			want:       MakeOrderResponse{},
			wantErr:    errChange,
			wantTxCall: true,
		},
		{
			name: "create entry error",
			tx:   &mockTxManager{},
			userRepo: mockUserBalanceRepo{
				update: func(ctx context.Context, attrs entities.UserChangeAttrs) (entities.UserBalance, error) {
					return entities.UserBalance{UserID: attrs.UserID, Balance: 40}, nil
				},
			},
			entryRepo: mockServiceEntryRepo{
				create: func(ctx context.Context, attrs entities.ServiceEntryAttrs) (entities.ServiceEntry, error) {
					return entities.ServiceEntry{}, errCreateEntry
				},
			},
			req: MakeOrderRequest{
				UserID:    "u1",
				ServiceID: "s1",
				OrderID:   "o1",
				Cost:      10,
			},
			want:       MakeOrderResponse{},
			wantErr:    errCreateEntry,
			wantTxCall: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := NewMakeOrderService(tt.tx, tt.userRepo, tt.entryRepo)
			got, err := svc.MakeOrder(ctx, tt.req)

			if err != tt.wantErr {
				t.Fatalf("MakeOrder() error = %v, want %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Fatalf("MakeOrder() got = %+v, want %+v", got, tt.want)
			}
			if tt.tx.called != tt.wantTxCall {
				t.Fatalf("WithinTx called = %v, want %v", tt.tx.called, tt.wantTxCall)
			}
		})
	}
}
