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

	"github.com/amirali-esmaili83/groupbuy/services/order/internal/auth"
	"github.com/amirali-esmaili83/groupbuy/services/order/internal/client"
	"github.com/amirali-esmaili83/groupbuy/services/order/internal/config"
	"github.com/amirali-esmaili83/groupbuy/services/order/internal/handler"
	"github.com/amirali-esmaili83/groupbuy/services/order/internal/httpx"
	"github.com/amirali-esmaili83/groupbuy/services/order/internal/middleware"
	"github.com/amirali-esmaili83/groupbuy/services/order/internal/repository"
	"github.com/amirali-esmaili83/groupbuy/services/order/internal/service"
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

	campaignClient := client.NewCampaignClient(
		cfg.CampaignBaseURL,
	)

	participationRepo := repository.NewParticipationRepository(
		pool,
	)

	participationService := service.NewParticipationService(
		campaignClient,
		participationRepo,
	)

	participationHandler := handler.NewParticipationHandler(
		participationService,
	)

	tokenValidator := auth.NewTokenValidator(
		cfg.JWTSecret,
	)

	r := chi.NewRouter()
	r.Get("/health", healthHandler)
	authMiddleware := middleware.Auth(
		tokenValidator.Validate,
	)
	r.With(authMiddleware).Post(
		"/campaigns/{id}/join",
		participationHandler.Join,
	)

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
	httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok", "service": "order"})
}
