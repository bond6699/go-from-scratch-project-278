package config

import (
	"errors"
	"fmt"
	"log/slog"
	"os"

	"github.com/joho/godotenv"
)

var (
	errDatabaseURLRequired = errors.New("DATABASE_URL is required")
	errDomainURLRequired   = errors.New("DATABASE_URL is required")
)

type Config struct {
	SentryDSN   string
	DatabaseURL string
	DomainURL   string
}

func Load(logger *slog.Logger) (*Config, error) {
	if err := godotenv.Load(".env"); err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("load .env file: %w", err)
	}

	cfg := &Config{
		SentryDSN:   os.Getenv("SENTRY_DSN"),
		DatabaseURL: os.Getenv("DATABASE_URL"),
		DomainURL:   os.Getenv("DOMAIN_URL"),
	}

	if cfg.DatabaseURL == "" {
		logger.Error("fatal loading .env config", "error", errDatabaseURLRequired)
		return nil, errDatabaseURLRequired
	}

	if cfg.DomainURL == "" {
		logger.Error("fatal loading .env config", "error", errDomainURLRequired)
		return nil, errDomainURLRequired
	}

	logger.Info("succes loading .env config")
	return cfg, nil
}
