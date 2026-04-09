package handler_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/LuccChagas/pismo-code/internal/domain"
	"github.com/LuccChagas/pismo-code/internal/handler"
	"github.com/LuccChagas/pismo-code/internal/handler/mocks"
)

func TestTransactionHandler_Create(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		svc := new(mocks.TransactionService)
		h := handler.NewTransactionHandler(svc)

		expected := domain.Transaction{
			TransactionID:   1,
			AccountID:       1,
			OperationTypeID: 4,
			Amount:          decimal.NewFromFloat(123.45),
		}

		svc.On("Create", mock.Anything, domain.CreateTransactionInput{
			AccountID:       1,
			OperationTypeID: 4,
			Amount:          decimal.NewFromFloat(123.45),
		}).Return(expected, nil)

		body, _ := json.Marshal(map[string]any{
			"account_id":        1,
			"operation_type_id": 4,
			"amount":            123.45,
		})
		req := httptest.NewRequest(http.MethodPost, "/transactions", bytes.NewReader(body))
		rec := httptest.NewRecorder()

		h.Create(rec, req)

		require.Equal(t, http.StatusCreated, rec.Code)

		var resp map[string]any
		require.NoError(t, json.NewDecoder(rec.Body).Decode(&resp))
		assert.Equal(t, float64(1), resp["transaction_id"])
		assert.Equal(t, float64(1), resp["account_id"])
		svc.AssertExpectations(t)
	})

	t.Run("invalid body", func(t *testing.T) {
		svc := new(mocks.TransactionService)
		h := handler.NewTransactionHandler(svc)

		req := httptest.NewRequest(http.MethodPost, "/transactions", bytes.NewReader([]byte("bad")))
		rec := httptest.NewRecorder()

		h.Create(rec, req)

		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("account not found", func(t *testing.T) {
		svc := new(mocks.TransactionService)
		h := handler.NewTransactionHandler(svc)

		svc.On("Create", mock.Anything, mock.Anything).Return(domain.Transaction{}, domain.ErrAccountNotFound)

		body, _ := json.Marshal(map[string]any{
			"account_id":        999,
			"operation_type_id": 1,
			"amount":            50.0,
		})
		req := httptest.NewRequest(http.MethodPost, "/transactions", bytes.NewReader(body))
		rec := httptest.NewRecorder()

		h.Create(rec, req)

		assert.Equal(t, http.StatusNotFound, rec.Code)
		svc.AssertExpectations(t)
	})

	t.Run("invalid amount", func(t *testing.T) {
		svc := new(mocks.TransactionService)
		h := handler.NewTransactionHandler(svc)

		svc.On("Create", mock.Anything, mock.Anything).Return(domain.Transaction{}, domain.ErrInvalidAmount)

		body, _ := json.Marshal(map[string]any{
			"account_id":        1,
			"operation_type_id": 1,
			"amount":            -10.0,
		})
		req := httptest.NewRequest(http.MethodPost, "/transactions", bytes.NewReader(body))
		rec := httptest.NewRecorder()

		h.Create(rec, req)

		assert.Equal(t, http.StatusBadRequest, rec.Code)
		svc.AssertExpectations(t)
	})
}
