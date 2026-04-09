package mocks

import (
	"context"

	"github.com/stretchr/testify/mock"

	"github.com/LuccChagas/pismo-code/internal/domain"
)

type AccountService struct {
	mock.Mock
}

func (m *AccountService) Create(ctx context.Context, documentNumber string) (domain.Account, error) {
	args := m.Called(ctx, documentNumber)
	return args.Get(0).(domain.Account), args.Error(1)
}

func (m *AccountService) GetByID(ctx context.Context, id int64) (domain.Account, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(domain.Account), args.Error(1)
}

type TransactionService struct {
	mock.Mock
}

func (m *TransactionService) Create(ctx context.Context, input domain.CreateTransactionInput) (domain.Transaction, error) {
	args := m.Called(ctx, input)
	return args.Get(0).(domain.Transaction), args.Error(1)
}
