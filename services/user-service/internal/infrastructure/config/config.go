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
	Port             string
	DatabaseURL      string
	JWTSecret        string
	AccessTTL        time.Duration
	RefreshTTL       time.Duration
	AllowedOrigins   []string
	CatalogURL       string
	TrustedProxyHops int
	BlobConnection   string // set: photos go to Azure Blob instead of UploadDir
	BlobContainer    string
	UploadDir        string
	PublicBaseURL    string
	KafkaBrokers     string // empty disables the outbox publisher
	KafkaTLS         bool
	KafkaUsername    string
	KafkaPassword    string
	KafkaTopic       string
	OutboxInterval   time.Duration
	OutboxBatch      int
}

func Load() (Config, error) {
	c := Config{
		Port:          getenv("PORT", "8081"),
		DatabaseURL:   os.Getenv("DATABASE_URL"),
		JWTSecret:     os.Getenv("JWT_SECRET"),
		CatalogURL:    getenv("CATALOG_URL", "http://catalog-service:8083"),
		UploadDir:     getenv("UPLOAD_DIR", "/data/uploads"),
		KafkaBrokers:  os.Getenv("KAFKA_BROKERS"),
		KafkaTopic:    getenv("KAFKA_TOPIC", "employee.profile.updated"),
		PublicBaseURL: strings.TrimRight(getenv("PUBLIC_BASE_URL", "http://localhost:8081"), "/"),
	}
	c.KafkaTLS = os.Getenv("KAFKA_TLS") == "true"
	c.KafkaUsername = os.Getenv("KAFKA_SASL_USERNAME")
	c.KafkaPassword = os.Getenv("KAFKA_SASL_PASSWORD")
	if c.KafkaUsername != "" && !c.KafkaTLS {
		return c, errors.New("KAFKA_SASL_USERNAME requires KAFKA_TLS=true: the password would be sent in clear text")
	}
	c.BlobConnection = os.Getenv("AZURE_STORAGE_CONNECTION_STRING")
	c.BlobContainer = getenv("AZURE_STORAGE_CONTAINER", "uploads")
	hops, err := strconv.Atoi(getenv("TRUSTED_PROXY_HOPS", "0"))
	if err != nil || hops < 0 {
		return c, errors.New("TRUSTED_PROXY_HOPS must be 0 or a positive integer")
	}
	c.TrustedProxyHops = hops
	if c.DatabaseURL == "" {
		return c, errors.New("DATABASE_URL is required")
	}
	if len(c.JWTSecret) < minSecretLen {
		return c, fmt.Errorf("JWT_SECRET is required and must be at least %d characters", minSecretLen)
	}
	mins, err := strconv.Atoi(getenv("JWT_EXPIRES_MINUTES", "15"))
	if err != nil || mins <= 0 {
		return c, errors.New("JWT_EXPIRES_MINUTES must be a positive integer")
	}
	c.AccessTTL = time.Duration(mins) * time.Minute
	days, err := strconv.Atoi(getenv("REFRESH_TOKEN_DAYS", "7"))
	if err != nil || days <= 0 {
		return c, errors.New("REFRESH_TOKEN_DAYS must be a positive integer")
	}
	c.RefreshTTL = time.Duration(days) * 24 * time.Hour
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
