package mocks

import (
	"context"

	"github.com/stretchr/testify/mock"

	"github.com/LuccChagas/pismo-code/internal/domain"
)

type AccountRepository struct {
	mock.Mock
}

func (m *AccountRepository) Create(ctx context.Context, documentNumber string) (domain.Account, error) {
	args := m.Called(ctx, documentNumber)
	return args.Get(0).(domain.Account), args.Error(1)
}

func (m *AccountRepository) GetByID(ctx context.Context, id int64) (domain.Account, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(domain.Account), args.Error(1)
}

type OperationTypeRepository struct {
	mock.Mock
}

func (m *OperationTypeRepository) GetByID(ctx context.Context, id int16) (domain.OperationType, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(domain.OperationType), args.Error(1)
}

type TransactionRepository struct {
	mock.Mock
}

func (m *TransactionRepository) Create(ctx context.Context, tx domain.Transaction) (domain.Transaction, error) {
	args := m.Called(ctx, tx)
	return args.Get(0).(domain.Transaction), args.Error(1)
}
