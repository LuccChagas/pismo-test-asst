package domain

import "context"

type AccountRepository interface {
	Create(ctx context.Context, documentNumber string) (Account, error)
	GetByID(ctx context.Context, id int64) (Account, error)
}

type OperationTypeRepository interface {
	GetByID(ctx context.Context, id int16) (OperationType, error)
}

type TransactionRepository interface {
	Create(ctx context.Context, tx Transaction) (Transaction, error)
}
