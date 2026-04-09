package handler_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/LuccChagas/pismo-code/internal/domain"
	"github.com/LuccChagas/pismo-code/internal/handler"
	"github.com/LuccChagas/pismo-code/internal/handler/mocks"
)

func TestAccountHandler_Create(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		svc := new(mocks.AccountService)
		h := handler.NewAccountHandler(svc)

		expected := domain.Account{AccountID: 1, DocumentNumber: "12345678900"}
		svc.On("Create", mock.Anything, "12345678900").Return(expected, nil)

		body, _ := json.Marshal(map[string]string{"document_number": "12345678900"})
		req := httptest.NewRequest(http.MethodPost, "/accounts", bytes.NewReader(body))
		rec := httptest.NewRecorder()

		h.Create(rec, req)

		require.Equal(t, http.StatusCreated, rec.Code)

		var resp domain.Account
		require.NoError(t, json.NewDecoder(rec.Body).Decode(&resp))
		assert.Equal(t, int64(1), resp.AccountID)
		assert.Equal(t, "12345678900", resp.DocumentNumber)
		svc.AssertExpectations(t)
	})

	t.Run("invalid body", func(t *testing.T) {
		svc := new(mocks.AccountService)
		h := handler.NewAccountHandler(svc)

		req := httptest.NewRequest(http.MethodPost, "/accounts", bytes.NewReader([]byte("invalid")))
		rec := httptest.NewRecorder()

		h.Create(rec, req)

		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("duplicate document", func(t *testing.T) {
		svc := new(mocks.AccountService)
		h := handler.NewAccountHandler(svc)

		svc.On("Create", mock.Anything, "12345678900").Return(domain.Account{}, domain.ErrDuplicateDocument)

		body, _ := json.Marshal(map[string]string{"document_number": "12345678900"})
		req := httptest.NewRequest(http.MethodPost, "/accounts", bytes.NewReader(body))
		rec := httptest.NewRecorder()

		h.Create(rec, req)

		assert.Equal(t, http.StatusConflict, rec.Code)
		svc.AssertExpectations(t)
	})
}

func TestAccountHandler_GetByID(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		svc := new(mocks.AccountService)
		h := handler.NewAccountHandler(svc)

		expected := domain.Account{AccountID: 1, DocumentNumber: "12345678900"}
		svc.On("GetByID", mock.Anything, int64(1)).Return(expected, nil)

		r := chi.NewRouter()
		r.Get("/accounts/{accountId}", h.GetByID)

		req := httptest.NewRequest(http.MethodGet, "/accounts/1", nil)
		rec := httptest.NewRecorder()

		r.ServeHTTP(rec, req)

		require.Equal(t, http.StatusOK, rec.Code)

		var resp domain.Account
		require.NoError(t, json.NewDecoder(rec.Body).Decode(&resp))
		assert.Equal(t, int64(1), resp.AccountID)
		svc.AssertExpectations(t)
	})

	t.Run("invalid id", func(t *testing.T) {
		svc := new(mocks.AccountService)
		h := handler.NewAccountHandler(svc)

		r := chi.NewRouter()
		r.Get("/accounts/{accountId}", h.GetByID)

		req := httptest.NewRequest(http.MethodGet, "/accounts/abc", nil)
		rec := httptest.NewRecorder()

		r.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("not found", func(t *testing.T) {
		svc := new(mocks.AccountService)
		h := handler.NewAccountHandler(svc)

		svc.On("GetByID", mock.Anything, int64(999)).Return(domain.Account{}, domain.ErrAccountNotFound)

		r := chi.NewRouter()
		r.Get("/accounts/{accountId}", h.GetByID)

		req := httptest.NewRequest(http.MethodGet, "/accounts/999", nil)
		rec := httptest.NewRecorder()

		r.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusNotFound, rec.Code)
		svc.AssertExpectations(t)
	})
}
