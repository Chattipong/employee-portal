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
	JWTTTL         time.Duration
	AllowedOrigins []string
}

func Load() (Config, error) {
	c := Config{
		Port:        getenv("PORT", "8081"),
		DatabaseURL: os.Getenv("DATABASE_URL"),
		JWTSecret:   os.Getenv("JWT_SECRET"),
	}
	if c.DatabaseURL == "" {
		return c, errors.New("DATABASE_URL is required")
	}
	if len(c.JWTSecret) < minSecretLen {
		return c, fmt.Errorf("JWT_SECRET is required and must be at least %d characters", minSecretLen)
	}
	mins, err := strconv.Atoi(getenv("JWT_EXPIRES_MINUTES", "60"))
	if err != nil || mins <= 0 {
		return c, errors.New("JWT_EXPIRES_MINUTES must be a positive integer")
	}
	c.JWTTTL = time.Duration(mins) * time.Minute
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
