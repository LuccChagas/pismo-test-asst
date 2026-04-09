package repository

import (
	"context"
	"math/big"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"

	"github.com/LuccChagas/pismo-code/internal/domain"
	"github.com/LuccChagas/pismo-code/internal/repository/sqlcgen"
)

type TransactionRepo struct {
	pool    *pgxpool.Pool
	queries *sqlcgen.Queries
}

func NewTransactionRepo(pool *pgxpool.Pool) *TransactionRepo {
	return &TransactionRepo{
		pool:    pool,
		queries: sqlcgen.New(pool),
	}
}

func (r *TransactionRepo) Create(ctx context.Context, tx domain.Transaction) (domain.Transaction, error) {
	params := sqlcgen.CreateTransactionParams{
		AccountID:       tx.AccountID,
		OperationTypeID: int16(tx.OperationTypeID),
		Amount:          decimalToNumeric(tx.Amount),
		EventDate: pgtype.Timestamptz{
			Time:  tx.EventDate,
			Valid: true,
		},
	}

	row, err := r.queries.CreateTransaction(ctx, params)
	if err != nil {
		return domain.Transaction{}, err
	}

	amount, err := numericToDecimal(row.Amount)
	if err != nil {
		return domain.Transaction{}, err
	}

	return domain.Transaction{
		TransactionID:   row.TransactionID,
		AccountID:       row.AccountID,
		OperationTypeID: row.OperationTypeID,
		Amount:          amount,
		EventDate:       row.EventDate.Time,
	}, nil
}

func decimalToNumeric(d decimal.Decimal) pgtype.Numeric {
	bi := d.Coefficient()
	exp := int32(d.Exponent())
	return pgtype.Numeric{
		Int:   bi,
		Exp:   exp,
		Valid: true,
	}
}

func numericToDecimal(n pgtype.Numeric) (decimal.Decimal, error) {
	if !n.Valid {
		return decimal.Zero, nil
	}
	if n.Int == nil {
		return decimal.Zero, nil
	}
	bi := new(big.Int).Set(n.Int)
	return decimal.NewFromBigInt(bi, n.Exp), nil
}
