package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/dias/test-effective-mobile/internal/config"
	httpapi "github.com/dias/test-effective-mobile/internal/http"
	"github.com/dias/test-effective-mobile/internal/repository/postgres"
	"github.com/dias/test-effective-mobile/internal/service"
	"go.uber.org/zap"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, err := config.Load()
	if err != nil {
		panic(fmt.Errorf("load config: %w", err))
	}

	logger, err := newLogger(cfg.App.Env)
	if err != nil {
		panic(fmt.Errorf("init logger: %w", err))
	}
	defer func() {
		_ = logger.Sync()
	}()

	pool, err := postgres.NewPool(ctx, cfg.Database.URL)
	if err != nil {
		logger.Fatal("connect to postgres", zap.Error(err))
	}
	defer pool.Close()

	repo := postgres.NewSubscriptionRepository(pool)
	subscriptionService := service.NewSubscriptionService(repo)
	router := httpapi.NewRouter(subscriptionService, logger)

	server := &http.Server{
		Addr:              cfg.HTTP.Address(),
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		logger.Info("http server started", zap.String("address", cfg.HTTP.Address()))
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Fatal("http server failed", zap.Error(err))
		}
	}()

	<-ctx.Done()
	logger.Info("shutdown signal received")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.Error("http server shutdown failed", zap.Error(err))
	}
}

func newLogger(env string) (*zap.Logger, error) {
	if env == "local" || env == "dev" || env == "development" {
		return zap.NewDevelopment()
	}

	return zap.NewProduction()
}
