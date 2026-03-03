package app

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/getsentry/sentry-go"
	"github.com/jackc/pgx/v5/pgxpool"

	"test_irt/internal/api/v1"
	"test_irt/internal/config"
	"test_irt/internal/infrastructure/http/handlers"
	"test_irt/internal/infrastructure/http/middleware"
	"test_irt/internal/service"
	"test_irt/internal/storage/postgres"
	"test_irt/pkg/auth"
	"test_irt/pkg/trace"
)

func Run(ctx context.Context, cfg *config.Config, log *slog.Logger) error {
	if err := sentry.Init(sentry.ClientOptions{Dsn: cfg.SentryDSN}); err != nil {
		log.Warn("sentry disabled", "err", err)
	}
	shutdownTrace, err := trace.Setup()
	if err != nil {
		return fmt.Errorf("setup trace: %w", err)
	}
	defer shutdownTrace(ctx)

	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("create pool: %w", err)
	}
	defer pool.Close()

	if err := postgres.RunMigrations(ctx, pool, cfg.MigrationsDir); err != nil {
		return fmt.Errorf("run migrations: %w", err)
	}

	store := postgres.NewStore(pool)
	oauthManager := auth.NewOAuthManager(cfg.JWTSecret, cfg.TokenTTL)
	authService := service.NewAuthService(store, oauthManager)
	orderService := service.NewOrderService(store, store, store)
	h := handlers.NewHandler(authService, orderService, oauthManager)

	handler := middleware.Logging(log)(api.NewRouter(h))

	srv := http.Server{Addr: cfg.HTTPAddr, Handler: handler, ReadHeaderTimeout: 5 * time.Second}
	log.Info("server started", "addr", cfg.HTTPAddr)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return fmt.Errorf("listen and serve: %w", err)
	}
	return nil
}
