package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/dmitryapareev/marsgrid/internal/app"
	"github.com/dmitryapareev/marsgrid/internal/config"
	"github.com/dmitryapareev/marsgrid/internal/storage/postgres"
	"github.com/dmitryapareev/marsgrid/internal/transport/httpapi"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	cfg := config.Load()
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()
	pool, err := connect(ctx, cfg.DatabaseURL)
	if err != nil {
		logger.Error("database_connection_failed", "error", err)
		os.Exit(1)
	}
	defer pool.Close()
	handler := httpapi.New(app.New(postgres.New(pool), logger), logger)
	server := &http.Server{Addr: cfg.HTTPAddr, Handler: handler, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: 60 * time.Second}
	go func() {
		<-ctx.Done()
		shutdownCtx, stop := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
		defer stop()
		_ = server.Shutdown(shutdownCtx)
	}()
	logger.Info("api_started", "address", cfg.HTTPAddr)
	if err = server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		logger.Error("api_failed", "error", err)
		os.Exit(1)
	}
	logger.Info("api_stopped")
}
func connect(ctx context.Context, url string) (*pgxpool.Pool, error) {
	var last error
	for i := 0; i < 20; i++ {
		pool, err := pgxpool.New(ctx, url)
		if err == nil {
			err = pool.Ping(ctx)
		}
		if err == nil {
			return pool, nil
		}
		if pool != nil {
			pool.Close()
		}
		last = err
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(time.Second):
		}
	}
	return nil, last
}
