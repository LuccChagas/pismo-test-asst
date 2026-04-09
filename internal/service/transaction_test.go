package service_test

import (
	"context"
	"testing"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/LuccChagas/pismo-code/internal/domain"
	"github.com/LuccChagas/pismo-code/internal/service"
	"github.com/LuccChagas/pismo-code/internal/service/mocks"
)

func TestTransactionService_Create(t *testing.T) {
	t.Run("purchase stores negative amount", func(t *testing.T) {
		acctRepo := new(mocks.AccountRepository)
		opRepo := new(mocks.OperationTypeRepository)
		txRepo := new(mocks.TransactionRepository)

		svc := service.NewTransactionService(txRepo, acctRepo, opRepo)

		acctRepo.On("GetByID", mock.Anything, int64(1)).
			Return(domain.Account{AccountID: 1, DocumentNumber: "12345678900"}, nil)

		opRepo.On("GetByID", mock.Anything, int16(1)).
			Return(domain.OperationType{OperationTypeID: 1, Description: "PURCHASE", IsDebit: true}, nil)

		txRepo.On("Create", mock.Anything, mock.MatchedBy(func(tx domain.Transaction) bool {
			return tx.Amount.Equal(decimal.NewFromFloat(-50.0)) && tx.AccountID == 1 && tx.OperationTypeID == 1
		})).Return(domain.Transaction{
			TransactionID:   1,
			AccountID:       1,
			OperationTypeID: 1,
			Amount:          decimal.NewFromFloat(-50.0),
		}, nil)

		input := domain.CreateTransactionInput{
			AccountID:       1,
			OperationTypeID: 1,
			Amount:          decimal.NewFromFloat(50.0),
		}

		result, err := svc.Create(context.Background(), input)

		require.NoError(t, err)
		assert.True(t, result.Amount.Equal(decimal.NewFromFloat(-50.0)))
		acctRepo.AssertExpectations(t)
		opRepo.AssertExpectations(t)
		txRepo.AssertExpectations(t)
	})

	t.Run("payment stores positive amount", func(t *testing.T) {
		acctRepo := new(mocks.AccountRepository)
		opRepo := new(mocks.OperationTypeRepository)
		txRepo := new(mocks.TransactionRepository)

		svc := service.NewTransactionService(txRepo, acctRepo, opRepo)

		acctRepo.On("GetByID", mock.Anything, int64(1)).
			Return(domain.Account{AccountID: 1, DocumentNumber: "12345678900"}, nil)

		opRepo.On("GetByID", mock.Anything, int16(4)).
			Return(domain.OperationType{OperationTypeID: 4, Description: "PAYMENT", IsDebit: false}, nil)

		txRepo.On("Create", mock.Anything, mock.MatchedBy(func(tx domain.Transaction) bool {
			return tx.Amount.Equal(decimal.NewFromFloat(60.0)) && tx.OperationTypeID == 4
		})).Return(domain.Transaction{
			TransactionID:   2,
			AccountID:       1,
			OperationTypeID: 4,
			Amount:          decimal.NewFromFloat(60.0),
		}, nil)

		input := domain.CreateTransactionInput{
			AccountID:       1,
			OperationTypeID: 4,
			Amount:          decimal.NewFromFloat(60.0),
		}

		result, err := svc.Create(context.Background(), input)

		require.NoError(t, err)
		assert.True(t, result.Amount.Equal(decimal.NewFromFloat(60.0)))
		txRepo.AssertExpectations(t)
	})

	t.Run("zero amount returns error", func(t *testing.T) {
		acctRepo := new(mocks.AccountRepository)
		opRepo := new(mocks.OperationTypeRepository)
		txRepo := new(mocks.TransactionRepository)

		svc := service.NewTransactionService(txRepo, acctRepo, opRepo)

		input := domain.CreateTransactionInput{
			AccountID:       1,
			OperationTypeID: 1,
			Amount:          decimal.Zero,
		}

		_, err := svc.Create(context.Background(), input)

		require.ErrorIs(t, err, domain.ErrInvalidAmount)
		txRepo.AssertNotCalled(t, "Create")
	})

	t.Run("negative amount returns error", func(t *testing.T) {
		acctRepo := new(mocks.AccountRepository)
		opRepo := new(mocks.OperationTypeRepository)
		txRepo := new(mocks.TransactionRepository)

		svc := service.NewTransactionService(txRepo, acctRepo, opRepo)

		input := domain.CreateTransactionInput{
			AccountID:       1,
			OperationTypeID: 1,
			Amount:          decimal.NewFromFloat(-10.0),
		}

		_, err := svc.Create(context.Background(), input)

		require.ErrorIs(t, err, domain.ErrInvalidAmount)
	})

	t.Run("account not found", func(t *testing.T) {
		acctRepo := new(mocks.AccountRepository)
		opRepo := new(mocks.OperationTypeRepository)
		txRepo := new(mocks.TransactionRepository)

		svc := service.NewTransactionService(txRepo, acctRepo, opRepo)

		acctRepo.On("GetByID", mock.Anything, int64(999)).
			Return(domain.Account{}, domain.ErrAccountNotFound)

		input := domain.CreateTransactionInput{
			AccountID:       999,
			OperationTypeID: 1,
			Amount:          decimal.NewFromFloat(50.0),
		}

		_, err := svc.Create(context.Background(), input)

		require.ErrorIs(t, err, domain.ErrAccountNotFound)
		txRepo.AssertNotCalled(t, "Create")
	})

	t.Run("operation type not found", func(t *testing.T) {
		acctRepo := new(mocks.AccountRepository)
		opRepo := new(mocks.OperationTypeRepository)
		txRepo := new(mocks.TransactionRepository)

		svc := service.NewTransactionService(txRepo, acctRepo, opRepo)

		acctRepo.On("GetByID", mock.Anything, int64(1)).
			Return(domain.Account{AccountID: 1, DocumentNumber: "12345678900"}, nil)

		opRepo.On("GetByID", mock.Anything, int16(99)).
			Return(domain.OperationType{}, domain.ErrOperationTypeNotFound)

		input := domain.CreateTransactionInput{
			AccountID:       1,
			OperationTypeID: 99,
			Amount:          decimal.NewFromFloat(50.0),
		}

		_, err := svc.Create(context.Background(), input)

		require.ErrorIs(t, err, domain.ErrOperationTypeNotFound)
		txRepo.AssertNotCalled(t, "Create")
	})
}
