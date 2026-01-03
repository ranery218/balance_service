package finishorder

import (
	"balance-service/internal/domain/entities"
	"balance-service/internal/domain/repository"
	"context"
	"errors"
	"testing"
)

var (
	errFinishGet    = errors.New("finish get error")
	errFinishDelete = errors.New("finish delete error")
	errFinishCreate = errors.New("finish create report error")
)

type mockTxManager struct {
	called bool
	err    error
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

type mockReportEntryRepo struct {
	create   func(ctx context.Context, attrs entities.ReportEntryAttrs) (entities.ReportEntry, error)
	getList  func(ctx context.Context, filter entities.ReportEntryFilter) ([]entities.ReportEntry, error)
}

func (m mockReportEntryRepo) Create(ctx context.Context, attrs entities.ReportEntryAttrs) (entities.ReportEntry, error) {
	if m.create == nil {
		return entities.ReportEntry{}, nil
	}
	return m.create(ctx, attrs)
}

func (m mockReportEntryRepo) GetList(ctx context.Context, filter entities.ReportEntryFilter) ([]entities.ReportEntry, error) {
	if m.getList == nil {
		return nil, nil
	}
	return m.getList(ctx, filter)
}

func TestFinishOrder(t *testing.T) {
	ctx := context.Background()

	tests := []struct {
		name        string
		tx          *mockTxManager
		entryRepo   repository.ServiceEntryRepo
		reportRepo  repository.ReportEntryRepo
		req         FinishOrderRequest
		want        FinishOrderResponse
		wantErr     error
		wantTxCall  bool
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
						Cost:      30,
					}, nil
				},
				delete: func(ctx context.Context, filter entities.ServiceEntryFilter) error {
					return nil
				},
			},
			reportRepo: mockReportEntryRepo{
				create: func(ctx context.Context, attrs entities.ReportEntryAttrs) (entities.ReportEntry, error) {
					return entities.ReportEntry{
						UserID:    attrs.UserID,
						ServiceID: attrs.ServiceID,
						OrderID:   attrs.OrderID,
						Cost:      attrs.Cost,
					}, nil
				},
			},
			req: FinishOrderRequest{
				UserID:    "u1",
				ServiceID: "s1",
				OrderID:   "o1",
			},
			want: FinishOrderResponse{
				UserID:    "u1",
				ServiceID: "s1",
				OrderID:   "o1",
				Cost:      30,
			},
			wantErr:    nil,
			wantTxCall: true,
		},
		{
			name: "get entry error",
			tx:   &mockTxManager{},
			entryRepo: mockServiceEntryRepo{
				get: func(ctx context.Context, filter entities.ServiceEntryFilter) (entities.ServiceEntry, error) {
					return entities.ServiceEntry{}, errFinishGet
				},
			},
			reportRepo: mockReportEntryRepo{},
			req:        FinishOrderRequest{UserID: "u1", ServiceID: "s1", OrderID: "o1"},
			want:       FinishOrderResponse{},
			wantErr:    errFinishGet,
			wantTxCall: true,
		},
		{
			name: "delete error",
			tx:   &mockTxManager{},
			entryRepo: mockServiceEntryRepo{
				get: func(ctx context.Context, filter entities.ServiceEntryFilter) (entities.ServiceEntry, error) {
					return entities.ServiceEntry{UserID: "u1", ServiceID: "s1", OrderID: "o1", Cost: 30}, nil
				},
				delete: func(ctx context.Context, filter entities.ServiceEntryFilter) error {
					return errFinishDelete
				},
			},
			reportRepo: mockReportEntryRepo{},
			req:        FinishOrderRequest{UserID: "u1", ServiceID: "s1", OrderID: "o1"},
			want:       FinishOrderResponse{},
			wantErr:    errFinishDelete,
			wantTxCall: true,
		},
		{
			name: "create report error",
			tx:   &mockTxManager{},
			entryRepo: mockServiceEntryRepo{
				get: func(ctx context.Context, filter entities.ServiceEntryFilter) (entities.ServiceEntry, error) {
					return entities.ServiceEntry{UserID: "u1", ServiceID: "s1", OrderID: "o1", Cost: 30}, nil
				},
				delete: func(ctx context.Context, filter entities.ServiceEntryFilter) error {
					return nil
				},
			},
			reportRepo: mockReportEntryRepo{
				create: func(ctx context.Context, attrs entities.ReportEntryAttrs) (entities.ReportEntry, error) {
					return entities.ReportEntry{}, errFinishCreate
				},
			},
			req:        FinishOrderRequest{UserID: "u1", ServiceID: "s1", OrderID: "o1"},
			want:       FinishOrderResponse{},
			wantErr:    errFinishCreate,
			wantTxCall: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := NewFinishOrderService(tt.tx, tt.entryRepo, tt.reportRepo)
			got, err := svc.FinishOrder(ctx, tt.req)

			if err != tt.wantErr {
				t.Fatalf("FinishOrder() error = %v, want %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Fatalf("FinishOrder() got = %+v, want %+v", got, tt.want)
			}
			if tt.tx.called != tt.wantTxCall {
				t.Fatalf("WithinTx called = %v, want %v", tt.tx.called, tt.wantTxCall)
			}
		})
	}
}
