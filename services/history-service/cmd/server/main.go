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
	"strings"
	"syscall"
	"time"

	"github.com/employee-portal/history-service/internal/delivery/messaging"
	"github.com/employee-portal/history-service/internal/delivery/rest"
	"github.com/employee-portal/history-service/internal/delivery/worker"
	"github.com/employee-portal/history-service/internal/infrastructure/config"
	"github.com/employee-portal/history-service/internal/infrastructure/postgres"
	"github.com/employee-portal/history-service/internal/infrastructure/security"
	"github.com/employee-portal/history-service/internal/usecase"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	kafkago "github.com/segmentio/kafka-go"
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
	repo := postgres.NewHistoryRepository(pool)
	tokens := security.NewJWTParser(cfg.JWTSecret)
	ids := security.UUIDGenerator{}

	// use cases (application layer)
	record := usecase.NewRecordEventUseCase(repo, ids)
	get := usecase.NewGetHistoryUseCase(repo, time.Now, cfg.RetentionDays)
	purge := usecase.NewPurgeHistoryUseCase(repo, time.Now, cfg.RetentionDays)
	verify := usecase.NewVerifyTokenUseCase(tokens)

	// delivery: Kafka consumer
	if cfg.KafkaBrokers != "" {
		reader := kafkago.NewReader(kafkago.ReaderConfig{
			Brokers:     strings.Split(cfg.KafkaBrokers, ","),
			GroupID:     cfg.KafkaGroupID,
			Topic:       cfg.KafkaTopic,
			StartOffset: kafkago.FirstOffset, // a new group reads from the beginning
			MinBytes:    1,
			MaxBytes:    1 << 20,
		})
		defer reader.Close()
		go messaging.NewConsumer(record, reader).Run(ctx)
		slog.Info("kafka consumer started", "topic", cfg.KafkaTopic, "group", cfg.KafkaGroupID)
	} else {
		slog.Warn("KAFKA_BROKERS not set: history will not be recorded")
	}

	// delivery: retention job
	go worker.RunPurge(ctx, purge, time.Hour)

	// delivery: HTTP
	h := rest.NewHistoryHandler(get)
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
		slog.Info("history-service listening", "port", cfg.Port)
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
