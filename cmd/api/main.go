// @title           Pismo API
// @version         1.0
// @description     Customer Account & Transactions API for Pismo Code Assessment
// @host            localhost:8080
// @BasePath        /

package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/LuccChagas/pismo-code/db"
	"github.com/LuccChagas/pismo-code/internal/config"
	"github.com/LuccChagas/pismo-code/internal/handler"
	"github.com/LuccChagas/pismo-code/internal/repository"
	"github.com/LuccChagas/pismo-code/internal/service"
)

func main() {
	cfg := config.Load()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("failed to ping database: %v", err)
	}
	log.Println("connected to database")

	runMigrations(cfg.DatabaseURL)

	// repositories
	acctRepo := repository.NewAccountRepo(pool)
	opRepo := repository.NewOperationTypeRepo(pool)
	txRepo := repository.NewTransactionRepo(pool)

	// services
	acctSvc := service.NewAccountService(acctRepo)
	txSvc := service.NewTransactionService(txRepo, acctRepo, opRepo)

	// handlers
	acctHandler := handler.NewAccountHandler(acctSvc)
	txHandler := handler.NewTransactionHandler(txSvc)

	router := handler.NewRouter(acctHandler, txHandler)

	srv := &http.Server{
		Addr:         cfg.Addr(),
		Handler:      router,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Printf("server listening on %s", cfg.Addr())
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server error: %v", err)
		}
	}()

	<-ctx.Done()
	log.Println("shutting down gracefully...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("forced shutdown: %v", err)
	}

	log.Println("server stopped")
}

func runMigrations(databaseURL string) {
	source, err := iofs.New(db.MigrationsFS, "migrations")
	if err != nil {
		log.Fatalf("failed to read migrations: %v", err)
	}

	m, err := migrate.NewWithSourceInstance("iofs", source, databaseURL)
	if err != nil {
		log.Fatalf("failed to create migrate instance: %v", err)
	}

	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		log.Fatalf("failed to run migrations: %v", err)
	}

	log.Println("migrations applied successfully")
}
