package reportentryrepo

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

type ReportEntryRepo struct {
	db *sql.DB
}

func NewReportEntryRepo(db *sql.DB) *ReportEntryRepo {
	return &ReportEntryRepo{
		db: db,
	}
}

func (r *ReportEntryRepo) Create(ctx context.Context, attrs entities.ReportEntryAttrs) (entities.ReportEntry, error) {
	db := helpers.DBFromCtx(ctx, r.db)
	ent := entities.ReportEntry{}

	if err := ctx.Err(); err != nil {
		return entities.ReportEntry{}, err
	}

	query := `INSERT INTO report_entry (user_id, service_id, order_id, cost) VALUES ($1, $2, $3, $4) RETURNING user_id, service_id, order_id, cost`

	if err := db.QueryRowContext(ctx, query, attrs.UserID, attrs.ServiceID, attrs.OrderID, attrs.Cost).Scan(&ent.UserID, &ent.ServiceID, &ent.OrderID, &ent.Cost); err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == pgerrcode.UniqueViolation {
			return entities.ReportEntry{}, domain.ErrReportEntryAlreadyExists
		}
		return entities.ReportEntry{}, err
	}

	return ent, nil
}

func (r *ReportEntryRepo) GetList(ctx context.Context, filter entities.ReportEntryFilter) ([]entities.ReportEntry, error) {
	db := helpers.DBFromCtx(ctx, r.db)
	ent := []entities.ReportEntry{}

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	query := `SELECT user_id, service_id, order_id, cost FROM report_entry`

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

	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	for rows.Next() {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		var entry entities.ReportEntry
		if err := rows.Scan(&entry.UserID, &entry.ServiceID, &entry.OrderID, &entry.Cost); err != nil {
			return nil, err
		}
		ent = append(ent, entry)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	if len(ent) == 0 {
		return nil, domain.ErrReportEntriesNotFound
	}

	return ent, nil
}
