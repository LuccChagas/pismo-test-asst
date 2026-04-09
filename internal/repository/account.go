package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/LuccChagas/pismo-code/internal/domain"
	"github.com/LuccChagas/pismo-code/internal/repository/sqlcgen"
)

const pgUniqueViolation = "23505"

type AccountRepo struct {
	pool    *pgxpool.Pool
	queries *sqlcgen.Queries
}

func NewAccountRepo(pool *pgxpool.Pool) *AccountRepo {
	return &AccountRepo{
		pool:    pool,
		queries: sqlcgen.New(pool),
	}
}

func (r *AccountRepo) Create(ctx context.Context, documentNumber string) (domain.Account, error) {
	row, err := r.queries.CreateAccount(ctx, documentNumber)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == pgUniqueViolation {
			return domain.Account{}, domain.ErrDuplicateDocument
		}
		return domain.Account{}, err
	}

	return domain.Account{
		AccountID:      row.AccountID,
		DocumentNumber: row.DocumentNumber,
		CreatedAt:      row.CreatedAt.Time,
	}, nil
}

func (r *AccountRepo) GetByID(ctx context.Context, id int64) (domain.Account, error) {
	row, err := r.queries.GetAccountByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Account{}, domain.ErrAccountNotFound
		}
		return domain.Account{}, err
	}

	return domain.Account{
		AccountID:      row.AccountID,
		DocumentNumber: row.DocumentNumber,
		CreatedAt:      row.CreatedAt.Time,
	}, nil
}
