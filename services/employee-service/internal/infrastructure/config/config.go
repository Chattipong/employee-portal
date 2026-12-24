// Package config loads service configuration from environment variables.
package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

const minSecretLen = 16

type Config struct {
	Port           string
	DatabaseURL    string
	JWTSecret      string
	AllowedOrigins []string
	CatalogURL     string
	UploadDir      string
	PublicBaseURL  string
	KafkaBrokers   string // empty disables the outbox publisher
	KafkaTopic     string
	OutboxInterval time.Duration
	OutboxBatch    int
}

func Load() (Config, error) {
	c := Config{
		Port:          getenv("PORT", "8082"),
		DatabaseURL:   os.Getenv("DATABASE_URL"),
		JWTSecret:     os.Getenv("JWT_SECRET"),
		CatalogURL:    getenv("CATALOG_URL", "http://catalog-service:8083"),
		UploadDir:     getenv("UPLOAD_DIR", "/data/uploads"),
		KafkaBrokers:  os.Getenv("KAFKA_BROKERS"),
		KafkaTopic:    getenv("KAFKA_TOPIC", "employee.profile.updated"),
		PublicBaseURL: strings.TrimRight(getenv("PUBLIC_BASE_URL", "http://localhost:8082"), "/"),
	}
	if c.DatabaseURL == "" {
		return c, errors.New("DATABASE_URL is required")
	}
	if len(c.JWTSecret) < minSecretLen {
		return c, fmt.Errorf("JWT_SECRET is required and must be at least %d characters", minSecretLen)
	}
	ms, err := strconv.Atoi(getenv("OUTBOX_POLL_INTERVAL_MS", "1000"))
	if err != nil || ms <= 0 {
		return c, errors.New("OUTBOX_POLL_INTERVAL_MS must be a positive integer")
	}
	c.OutboxInterval = time.Duration(ms) * time.Millisecond
	if c.OutboxBatch, err = strconv.Atoi(getenv("OUTBOX_BATCH_SIZE", "50")); err != nil || c.OutboxBatch <= 0 {
		return c, errors.New("OUTBOX_BATCH_SIZE must be a positive integer")
	}
	for _, o := range strings.Split(getenv("ALLOWED_ORIGINS", "http://localhost:5173"), ",") {
		if o = strings.TrimSpace(o); o != "" {
			c.AllowedOrigins = append(c.AllowedOrigins, o)
		}
	}
	return c, nil
}

func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
