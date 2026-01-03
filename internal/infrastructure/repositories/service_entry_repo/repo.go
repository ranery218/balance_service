package serviceentryrepo

import (
	"balance-service/internal/domain"
	"balance-service/internal/domain/entities"
	"balance-service/internal/infrastructure/repositories/helpers"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5/pgconn"
)

type ServiceEntryRepo struct {
	db *sql.DB
}

func NewServiceEntryRepo(db *sql.DB) *ServiceEntryRepo {
	return &ServiceEntryRepo{
		db: db,
	}
}

func (r *ServiceEntryRepo) Create(ctx context.Context, attrs entities.ServiceEntryAttrs) (entities.ServiceEntry, error) {
	db := helpers.DBFromCtx(ctx, r.db)
	ent := entities.ServiceEntry{}

	if err := ctx.Err(); err != nil {
		return entities.ServiceEntry{}, err
	}

	query := `INSERT INTO service_entry (user_id, service_id, order_id, cost) VALUES ($1, $2, $3, $4) RETURNING user_id, service_id, order_id, cost`

	if err := db.QueryRowContext(ctx, query, attrs.UserID, attrs.ServiceID, attrs.OrderID, attrs.Cost).Scan(&ent.UserID, &ent.ServiceID, &ent.OrderID, &ent.Cost); err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == pgerrcode.UniqueViolation {
			return entities.ServiceEntry{}, domain.ErrServiceEntryAlreadyExists
		}
		return entities.ServiceEntry{}, err
	}

	return ent, nil
}

func (r *ServiceEntryRepo) Get(ctx context.Context, filter entities.ServiceEntryFilter) (entities.ServiceEntry, error) {
	db := helpers.DBFromCtx(ctx, r.db)
	ent := entities.ServiceEntry{}

	if err := ctx.Err(); err != nil {
		return entities.ServiceEntry{}, err
	}

	query := `SELECT user_id, service_id, order_id, cost FROM service_entry`

	filters := []string{}
	args := []any{}
	argsCount := 0

	if filter.UserID.IsSome() {
		argsCount++
		filters = append(filters, fmt.Sprintf("user_id = $%d", argsCount))
		args = append(args, filter.UserID.MustGet())
	}

	if filter.ServiceID.IsSome() {
		argsCount++
		filters = append(filters, fmt.Sprintf("service_id = $%d", argsCount))
		args = append(args, filter.ServiceID.MustGet())
	}

	if filter.OrderID.IsSome() {
		argsCount++
		filters = append(filters, fmt.Sprintf("order_id = $%d", argsCount))
		args = append(args, filter.OrderID.MustGet())
	}

	if argsCount != 0 {
		query += fmt.Sprintf(" WHERE %s", strings.Join(filters, " AND "))
	}

	if err := db.QueryRowContext(ctx, query, args...).Scan(&ent.UserID, &ent.ServiceID, &ent.OrderID, &ent.Cost); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return entities.ServiceEntry{}, domain.ErrServiceEntryNotFound
		}
		return entities.ServiceEntry{}, err
	}

	return ent, nil
}

func (r *ServiceEntryRepo) Delete(ctx context.Context, filter entities.ServiceEntryFilter) error {
	db := helpers.DBFromCtx(ctx, r.db)
	query := `DELETE FROM service_entry WHERE user_id = $1 AND service_id = $2 AND order_id = $3`

	if err := ctx.Err(); err != nil {
		return err
	}

	_, err := db.ExecContext(ctx, query, filter.UserID.MustGet(), filter.ServiceID.MustGet(), filter.OrderID.MustGet())
	return err
}
