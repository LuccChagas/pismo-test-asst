package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/LuccChagas/pismo-code/internal/domain"
	"github.com/LuccChagas/pismo-code/internal/repository/sqlcgen"
)

type OperationTypeRepo struct {
	pool    *pgxpool.Pool
	queries *sqlcgen.Queries
}

func NewOperationTypeRepo(pool *pgxpool.Pool) *OperationTypeRepo {
	return &OperationTypeRepo{
		pool:    pool,
		queries: sqlcgen.New(pool),
	}
}

func (r *OperationTypeRepo) GetByID(ctx context.Context, id int16) (domain.OperationType, error) {
	row, err := r.queries.GetOperationTypeByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.OperationType{}, domain.ErrOperationTypeNotFound
		}
		return domain.OperationType{}, err
	}

	return domain.OperationType{
		OperationTypeID: row.OperationTypeID,
		Description:     row.Description,
		IsDebit:         row.IsDebit,
	}, nil
}
