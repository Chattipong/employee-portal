// Package config loads service configuration from environment variables.
package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/employee-portal/history-service/internal/domain"
)

const minSecretLen = 16

type Config struct {
	Port           string
	DatabaseURL    string
	JWTSecret      string
	AllowedOrigins []string
	KafkaBrokers   string // empty disables the consumer
	KafkaTLS       bool
	KafkaUsername  string
	KafkaPassword  string
	KafkaTopic     string
	KafkaGroupID   string
	RetentionDays  int // history older than this is deleted
}

func Load() (Config, error) {
	c := Config{
		Port:         getenv("PORT", "8084"),
		DatabaseURL:  os.Getenv("DATABASE_URL"),
		JWTSecret:    os.Getenv("JWT_SECRET"),
		KafkaBrokers: os.Getenv("KAFKA_BROKERS"),
		KafkaTopic:   getenv("KAFKA_TOPIC", "employee.profile.updated"),
		KafkaGroupID: getenv("KAFKA_GROUP_ID", "history-service"),
	}
	c.KafkaTLS = os.Getenv("KAFKA_TLS") == "true"
	c.KafkaUsername = os.Getenv("KAFKA_SASL_USERNAME")
	c.KafkaPassword = os.Getenv("KAFKA_SASL_PASSWORD")
	if c.KafkaUsername != "" && !c.KafkaTLS {
		return c, errors.New("KAFKA_SASL_USERNAME requires KAFKA_TLS=true: the password would be sent in clear text")
	}
	if c.DatabaseURL == "" {
		return c, errors.New("DATABASE_URL is required")
	}
	if len(c.JWTSecret) < minSecretLen {
		return c, fmt.Errorf("JWT_SECRET is required and must be at least %d characters", minSecretLen)
	}
	d, err := strconv.Atoi(getenv("HISTORY_RETENTION_DAYS", "7"))
	if err != nil {
		return c, errors.New("HISTORY_RETENTION_DAYS must be an integer")
	}
	if err := domain.ValidateRetentionDays(d); err != nil {
		return c, fmt.Errorf("HISTORY_RETENTION_DAYS: %w", err)
	}
	c.RetentionDays = d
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
