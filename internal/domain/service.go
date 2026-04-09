package domain

import (
	"context"

	"github.com/shopspring/decimal"
)

type CreateTransactionInput struct {
	AccountID       int64           `json:"account_id"`
	OperationTypeID int16           `json:"operation_type_id"`
	Amount          decimal.Decimal `json:"amount"`
}

type AccountService interface {
	Create(ctx context.Context, documentNumber string) (Account, error)
	GetByID(ctx context.Context, id int64) (Account, error)
}

type TransactionService interface {
	Create(ctx context.Context, input CreateTransactionInput) (Transaction, error)
}
