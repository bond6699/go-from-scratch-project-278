package config

import (
	"errors"
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	SentryDSN   string
	DatabaseURL string
	DomainURL   string
}

func Load() (*Config, error) {
	if err := godotenv.Load(".env"); err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("load .env file: %w", err)
	}

	cfg := &Config{
		SentryDSN:   os.Getenv("SENTRY_DSN"),
		DatabaseURL: os.Getenv("DATABASE_URL"),
		DomainURL:   os.Getenv("DOMAIN_URL"),
	}

	if cfg.SentryDSN == "" {
		return nil, errors.New("SENTRY_DSN is required")
	}

	if cfg.DatabaseURL == "" {
		return nil, errors.New("DATABASE_URL is required")
	}

	if cfg.DomainURL == "" {
		return nil, errors.New("DOMAIN_URL is required")
	}

	return cfg, nil
}
