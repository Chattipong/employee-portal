// Command server is the composition root: it wires concrete adapters
// (Postgres, JWT, Gin) into the use cases.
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

	"github.com/employee-portal/user-service/internal/delivery/rest"
	"github.com/employee-portal/user-service/internal/delivery/worker"
	"github.com/employee-portal/user-service/internal/infrastructure/catalog"
	"github.com/employee-portal/user-service/internal/infrastructure/config"
	"github.com/employee-portal/user-service/internal/infrastructure/kafka"
	"github.com/employee-portal/user-service/internal/infrastructure/postgres"
	"github.com/employee-portal/user-service/internal/infrastructure/security"
	"github.com/employee-portal/user-service/internal/infrastructure/storage"
	"github.com/employee-portal/user-service/internal/usecase"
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
	refreshTokens := postgres.NewRefreshTokenRepository(pool)
	tokens := security.NewJWTService(cfg.JWTSecret, cfg.AccessTTL)
	hasher := security.NewBcryptHasher(0)
	refreshGen := security.RefreshTokenGenerator{}
	photos, files, err := photoStorage(cfg)
	if err != nil {
		return err
	}
	catalogClient := catalog.NewClient(cfg.CatalogURL)
	ids := security.UUIDGenerator{}

	// use cases (application layer)
	get := usecase.NewGetProfileUseCase(users)
	update := usecase.NewUpdateProfileUseCase(users, catalogClient, ids, time.Now)
	skills := usecase.NewUpdateSkillsUseCase(users, catalogClient, ids, time.Now)
	photo := usecase.NewUploadPhotoUseCase(users, photos, ids, time.Now)
	verify := usecase.NewVerifyTokenUseCase(tokens)
	login := usecase.NewLoginUseCase(users, hasher, tokens, refreshGen, refreshTokens, ids, time.Now, cfg.RefreshTTL)
	refresh := usecase.NewRefreshUseCase(users, tokens, refreshGen, refreshTokens, ids, time.Now, cfg.RefreshTTL)
	logout := usecase.NewLogoutUseCase(refreshTokens, refreshGen, time.Now)
	me := usecase.NewGetMeUseCase(users)
	changeEmail := usecase.NewChangeEmailUseCase(users, hasher, refreshTokens, refreshGen, ids, time.Now)

	// delivery
	h := rest.NewProfileHandler(get, update, skills, photo,
		func(key string) string { return cfg.PublicBaseURL + "/files/" + key })
	auth := rest.NewAuthHandler(login, refresh, logout, me, changeEmail, int(cfg.AccessTTL.Seconds()))
	if cfg.KafkaBrokers != "" {
		pub := kafka.NewPublisher(cfg.KafkaBrokers, cfg.KafkaTopic,
			kafka.Security{TLS: cfg.KafkaTLS, Username: cfg.KafkaUsername, Password: cfg.KafkaPassword})
		defer pub.Close()
		outbox := usecase.NewPublishOutboxUseCase(postgres.NewOutboxRepository(pool), pub, cfg.OutboxBatch)
		go worker.RunOutbox(ctx, outbox, cfg.OutboxInterval)
		slog.Info("outbox publisher started", "topic", cfg.KafkaTopic)
	} else {
		slog.Warn("KAFKA_BROKERS not set: outbox events are stored but not published")
	}

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           rest.NewRouter(h, auth, verify, cfg.AllowedOrigins, files, cfg.TrustedProxyHops),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		slog.Info("user-service listening", "port", cfg.Port)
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

// photoStorage picks Azure Blob when configured, the local disk otherwise.
func photoStorage(cfg config.Config) (usecase.ObjectStorage, rest.Files, error) {
	if cfg.BlobConnection != "" {
		s, err := storage.NewBlobStorage(cfg.BlobConnection, cfg.BlobContainer)
		if err != nil {
			return nil, nil, err
		}
		return s, rest.StoredFiles(s), nil
	}
	s, err := storage.NewLocalStorage(cfg.UploadDir)
	if err != nil {
		return nil, nil, err
	}
	return s, rest.LocalFiles(s.Root()), nil
}
