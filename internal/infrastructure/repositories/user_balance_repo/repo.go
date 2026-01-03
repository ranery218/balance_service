package userbalancerepo

import (
	"balance-service/internal/domain"
	"balance-service/internal/domain/entities"
	"balance-service/internal/infrastructure/repositories/helpers"
	"context"
	"database/sql"
	"errors"

	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5/pgconn"
)

type UserBalanceRepo struct {
	db *sql.DB
}

func NewUserBalanceRepo(db *sql.DB) *UserBalanceRepo {
	return &UserBalanceRepo{
		db: db,
	}
}

func (r *UserBalanceRepo) Create(ctx context.Context, attrs entities.UserChangeAttrs) (entities.UserBalance, error) {
	db := helpers.DBFromCtx(ctx, r.db)
	ent := entities.UserBalance{}

	if err := ctx.Err(); err != nil {
		return entities.UserBalance{}, err
	}

	query := `INSERT INTO user_balance (user_id, balance) VALUES ($1, $2) RETURNING user_id, balance`

	if err := db.QueryRowContext(ctx, query, attrs.UserID, attrs.Value).Scan(&ent.UserID, &ent.Balance); err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == pgerrcode.UniqueViolation {
			return entities.UserBalance{}, domain.ErrUserBalanceAlreadyExists
		}
		return entities.UserBalance{}, err
	}

	return ent, nil
}

func (r *UserBalanceRepo) Update(ctx context.Context, attrs entities.UserChangeAttrs) (entities.UserBalance, error) {
	db := helpers.DBFromCtx(ctx, r.db)
	ent := entities.UserBalance{}

	if err := ctx.Err(); err != nil {
		return entities.UserBalance{}, err
	}

	query := `UPDATE user_balance SET balance = $1 WHERE user_id = $2 RETURNING user_id, balance`

	if err := db.QueryRowContext(ctx, query, attrs.Value, attrs.UserID).Scan(&ent.UserID, &ent.Balance); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return entities.UserBalance{}, domain.ErrUserBalanceNotFound
		}
		return entities.UserBalance{}, err
	}

	return ent, nil
}

func (r *UserBalanceRepo) Get(ctx context.Context, filter entities.UserChangeFilter) (entities.UserBalance, error) {
	db := helpers.DBFromCtx(ctx, r.db)
	ent := entities.UserBalance{}

	if err := ctx.Err(); err != nil {
		return entities.UserBalance{}, err
	}

	query := `SELECT user_id, balance FROM user_balance WHERE user_id = $1`

	if err := db.QueryRowContext(ctx, query, filter.UserID).Scan(&ent.UserID, &ent.Balance); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return entities.UserBalance{}, domain.ErrUserBalanceNotFound
		}
		return entities.UserBalance{}, err
	}

	return ent, nil
}
