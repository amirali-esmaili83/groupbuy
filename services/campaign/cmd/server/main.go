package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/amirali-esmaili83/groupbuy/services/campaign/internal/auth"
	"github.com/amirali-esmaili83/groupbuy/services/campaign/internal/config"
	"github.com/amirali-esmaili83/groupbuy/services/campaign/internal/handler"
	"github.com/amirali-esmaili83/groupbuy/services/campaign/internal/httpx"
	"github.com/amirali-esmaili83/groupbuy/services/campaign/internal/middleware"
	"github.com/amirali-esmaili83/groupbuy/services/campaign/internal/repository"
	"github.com/amirali-esmaili83/groupbuy/services/campaign/internal/service"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	if err := run(); err != nil {
		slog.Error("service failed", "error", err)
		os.Exit(1)
	}
}

func run() error {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	dbCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	pool, err := pgxpool.New(dbCtx, cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("create db pool: %w", err)
	}
	defer pool.Close()

	err = pool.Ping(dbCtx)
	if err != nil {
		return fmt.Errorf("connect db: %w", err)
	}
	slog.Info("connected to database")

	tokenParser := auth.NewTokenParser(cfg.JWTSecret)
	campaignRepo := repository.NewCampaignRepository(pool)
	campaignService := service.NewCampaignService(campaignRepo)
	campaignHandler := handler.NewCampaignHandler(campaignService)

	r := chi.NewRouter()
	r.Get("/health", healthHandler)
	r.With(middleware.Auth(tokenParser.Parse)).Post("/campaigns", campaignHandler.Create)
	r.Get("/campaigns/{id}", campaignHandler.Get)
	r.Get("/campaigns", campaignHandler.List)
	r.With(middleware.Auth(tokenParser.Parse)).Post("/campaigns/{id}/cancel", campaignHandler.Cancel)

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           r,
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       time.Minute,
	}

	errCh := make(chan error, 1)
	go func() {
		slog.Info("server starting", "port", cfg.Port)
		err := srv.ListenAndServe()
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	select {
	case err := <-errCh:
		return fmt.Errorf("run server: %w", err)
	case <-ctx.Done():
		stop()
		slog.Info("shutting down")
	}

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	err = srv.Shutdown(shutdownCtx)
	if err != nil {
		return fmt.Errorf("shutdown server: %w", err)
	}
	slog.Info("server stopped")
	return nil
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
