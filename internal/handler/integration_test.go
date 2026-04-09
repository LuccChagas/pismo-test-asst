package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"

	"github.com/LuccChagas/pismo-code/internal/handler"
	"github.com/LuccChagas/pismo-code/internal/repository"
	"github.com/LuccChagas/pismo-code/internal/service"
)

func setupIntegrationTest(t *testing.T) (*httptest.Server, func()) {
	t.Helper()

	ctx := context.Background()

	pgContainer, err := postgres.Run(ctx, "postgres:16-alpine",
		postgres.WithDatabase("pismo_test"),
		postgres.WithUsername("test"),
		postgres.WithPassword("test"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(30*time.Second),
		),
	)
	require.NoError(t, err)

	connStr, err := pgContainer.ConnectionString(ctx, "sslmode=disable")
	require.NoError(t, err)

	migrationsPath := filepath.Join("..", "..", "db", "migrations")
	m, err := migrate.New(fmt.Sprintf("file://%s", migrationsPath), connStr)
	require.NoError(t, err)

	err = m.Up()
	require.NoError(t, err)

	pool, err := pgxpool.New(ctx, connStr)
	require.NoError(t, err)

	acctRepo := repository.NewAccountRepo(pool)
	opRepo := repository.NewOperationTypeRepo(pool)
	txRepo := repository.NewTransactionRepo(pool)

	acctSvc := service.NewAccountService(acctRepo)
	txSvc := service.NewTransactionService(txRepo, acctRepo, opRepo)

	acctHandler := handler.NewAccountHandler(acctSvc)
	txHandler := handler.NewTransactionHandler(txSvc)

	router := handler.NewRouter(acctHandler, txHandler)
	server := httptest.NewServer(router)

	cleanup := func() {
		server.Close()
		pool.Close()
		pgContainer.Terminate(ctx)
	}

	return server, cleanup
}

func TestIntegration_CreateAndGetAccount(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	server, cleanup := setupIntegrationTest(t)
	defer cleanup()

	// create account
	body, _ := json.Marshal(map[string]string{"document_number": "12345678900"})
	resp, err := http.Post(server.URL+"/accounts", "application/json", bytes.NewReader(body))
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, resp.StatusCode)

	var created map[string]any
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&created))
	resp.Body.Close()

	accountID := created["account_id"].(float64)
	assert.Equal(t, "12345678900", created["document_number"])
	assert.Greater(t, accountID, float64(0))

	// get account
	resp, err = http.Get(fmt.Sprintf("%s/accounts/%.0f", server.URL, accountID))
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, resp.StatusCode)

	var fetched map[string]any
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&fetched))
	resp.Body.Close()

	assert.Equal(t, accountID, fetched["account_id"])
	assert.Equal(t, "12345678900", fetched["document_number"])
}

func TestIntegration_CreateAccount_DuplicateDocument(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	server, cleanup := setupIntegrationTest(t)
	defer cleanup()

	body, _ := json.Marshal(map[string]string{"document_number": "99988877766"})

	resp, err := http.Post(server.URL+"/accounts", "application/json", bytes.NewReader(body))
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, resp.StatusCode)
	resp.Body.Close()

	resp, err = http.Post(server.URL+"/accounts", "application/json", bytes.NewReader(body))
	require.NoError(t, err)
	assert.Equal(t, http.StatusConflict, resp.StatusCode)
	resp.Body.Close()
}

func TestIntegration_GetAccount_NotFound(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	server, cleanup := setupIntegrationTest(t)
	defer cleanup()

	resp, err := http.Get(server.URL + "/accounts/99999")
	require.NoError(t, err)
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	resp.Body.Close()
}

func TestIntegration_CreateTransaction_Purchase(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	server, cleanup := setupIntegrationTest(t)
	defer cleanup()

	// create account first
	body, _ := json.Marshal(map[string]string{"document_number": "12345678900"})
	resp, err := http.Post(server.URL+"/accounts", "application/json", bytes.NewReader(body))
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, resp.StatusCode)

	var acct map[string]any
	json.NewDecoder(resp.Body).Decode(&acct)
	resp.Body.Close()

	// create purchase transaction (type 1 = PURCHASE, debit)
	txBody, _ := json.Marshal(map[string]any{
		"account_id":        acct["account_id"],
		"operation_type_id": 1,
		"amount":            50.0,
	})
	resp, err = http.Post(server.URL+"/transactions", "application/json", bytes.NewReader(txBody))
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, resp.StatusCode)

	var tx map[string]any
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&tx))
	resp.Body.Close()

	// amount should be stored as negative for purchases
	assert.Equal(t, float64(-50), tx["amount"].(float64))
	assert.Equal(t, float64(1), tx["operation_type_id"].(float64))
}

func TestIntegration_CreateTransaction_Payment(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	server, cleanup := setupIntegrationTest(t)
	defer cleanup()

	body, _ := json.Marshal(map[string]string{"document_number": "12345678900"})
	resp, err := http.Post(server.URL+"/accounts", "application/json", bytes.NewReader(body))
	require.NoError(t, err)
	var acct map[string]any
	json.NewDecoder(resp.Body).Decode(&acct)
	resp.Body.Close()

	// create payment transaction (type 4 = PAYMENT, credit)
	txBody, _ := json.Marshal(map[string]any{
		"account_id":        acct["account_id"],
		"operation_type_id": 4,
		"amount":            60.0,
	})
	resp, err = http.Post(server.URL+"/transactions", "application/json", bytes.NewReader(txBody))
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, resp.StatusCode)

	var tx map[string]any
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&tx))
	resp.Body.Close()

	// amount should be positive for payments
	assert.Equal(t, float64(60), tx["amount"].(float64))
}

func TestIntegration_CreateTransaction_InvalidAccount(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	server, cleanup := setupIntegrationTest(t)
	defer cleanup()

	txBody, _ := json.Marshal(map[string]any{
		"account_id":        99999,
		"operation_type_id": 1,
		"amount":            50.0,
	})
	resp, err := http.Post(server.URL+"/transactions", "application/json", bytes.NewReader(txBody))
	require.NoError(t, err)
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	resp.Body.Close()
}

func TestIntegration_CreateTransaction_InvalidOperationType(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	server, cleanup := setupIntegrationTest(t)
	defer cleanup()

	body, _ := json.Marshal(map[string]string{"document_number": "12345678900"})
	resp, err := http.Post(server.URL+"/accounts", "application/json", bytes.NewReader(body))
	require.NoError(t, err)
	var acct map[string]any
	json.NewDecoder(resp.Body).Decode(&acct)
	resp.Body.Close()

	txBody, _ := json.Marshal(map[string]any{
		"account_id":        acct["account_id"],
		"operation_type_id": 99,
		"amount":            50.0,
	})
	resp, err = http.Post(server.URL+"/transactions", "application/json", bytes.NewReader(txBody))
	require.NoError(t, err)
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	resp.Body.Close()
}
