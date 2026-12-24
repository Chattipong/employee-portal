// Command server is the composition root: it wires concrete adapters
// (Postgres, bcrypt, JWT, Gin) into the use cases.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/employee-portal/auth-service/internal/delivery/rest"
	"github.com/employee-portal/auth-service/internal/infrastructure/config"
	"github.com/employee-portal/auth-service/internal/infrastructure/postgres"
	"github.com/employee-portal/auth-service/internal/infrastructure/security"
	"github.com/employee-portal/auth-service/internal/usecase"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	if err := run(); err != nil {
		slog.Error("fatal", "err", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	if os.Getenv("GIN_MODE") == "" {
		gin.SetMode(gin.ReleaseMode)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	if err := pool.Ping(ctx); err != nil {
		return err
	}

	// adapters (outer layer)
	users := postgres.NewUserRepository(pool)
	hasher := security.NewBcryptHasher(0)
	tokens := security.NewJWTService(cfg.JWTSecret, cfg.JWTTTL)

	// use cases (application layer)
	login := usecase.NewLoginUseCase(users, hasher, tokens)
	verify := usecase.NewVerifyTokenUseCase(tokens)

	// delivery
	h := rest.NewAuthHandler(login, int(cfg.JWTTTL.Seconds()))
	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           rest.NewRouter(h, verify, cfg.AllowedOrigins),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		slog.Info("auth-service listening", "port", cfg.Port)
		errCh <- srv.ListenAndServe()
	}()

	select {
	case err := <-errCh:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return srv.Shutdown(shutdownCtx)
	}
	return nil
}
