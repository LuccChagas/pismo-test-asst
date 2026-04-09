package service_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/LuccChagas/pismo-code/internal/domain"
	"github.com/LuccChagas/pismo-code/internal/service"
	"github.com/LuccChagas/pismo-code/internal/service/mocks"
)

func TestAccountService_Create(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		repo := new(mocks.AccountRepository)
		svc := service.NewAccountService(repo)

		expected := domain.Account{
			AccountID:      1,
			DocumentNumber: "12345678900",
		}

		repo.On("Create", mock.Anything, "12345678900").Return(expected, nil)

		result, err := svc.Create(context.Background(), "12345678900")

		require.NoError(t, err)
		assert.Equal(t, expected.AccountID, result.AccountID)
		assert.Equal(t, expected.DocumentNumber, result.DocumentNumber)
		repo.AssertExpectations(t)
	})

	t.Run("empty document number", func(t *testing.T) {
		repo := new(mocks.AccountRepository)
		svc := service.NewAccountService(repo)

		_, err := svc.Create(context.Background(), "")

		require.ErrorIs(t, err, domain.ErrInvalidDocumentNumber)
		repo.AssertNotCalled(t, "Create")
	})

	t.Run("whitespace only document number", func(t *testing.T) {
		repo := new(mocks.AccountRepository)
		svc := service.NewAccountService(repo)

		_, err := svc.Create(context.Background(), "   ")

		require.ErrorIs(t, err, domain.ErrInvalidDocumentNumber)
		repo.AssertNotCalled(t, "Create")
	})

	t.Run("duplicate document", func(t *testing.T) {
		repo := new(mocks.AccountRepository)
		svc := service.NewAccountService(repo)

		repo.On("Create", mock.Anything, "12345678900").Return(domain.Account{}, domain.ErrDuplicateDocument)

		_, err := svc.Create(context.Background(), "12345678900")

		require.ErrorIs(t, err, domain.ErrDuplicateDocument)
		repo.AssertExpectations(t)
	})
}

func TestAccountService_GetByID(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		repo := new(mocks.AccountRepository)
		svc := service.NewAccountService(repo)

		expected := domain.Account{
			AccountID:      1,
			DocumentNumber: "12345678900",
		}

		repo.On("GetByID", mock.Anything, int64(1)).Return(expected, nil)

		result, err := svc.GetByID(context.Background(), 1)

		require.NoError(t, err)
		assert.Equal(t, expected, result)
		repo.AssertExpectations(t)
	})

	t.Run("not found", func(t *testing.T) {
		repo := new(mocks.AccountRepository)
		svc := service.NewAccountService(repo)

		repo.On("GetByID", mock.Anything, int64(999)).Return(domain.Account{}, domain.ErrAccountNotFound)

		_, err := svc.GetByID(context.Background(), 999)

		require.ErrorIs(t, err, domain.ErrAccountNotFound)
		repo.AssertExpectations(t)
	})
}
