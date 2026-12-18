package config

import (
	"errors"
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

var (
	ErrLoadEnv = errors.New("failed load .env file: ")
)

type Config struct {
	SentryDSN string
}

func Load() (*Config, error) {
	err := godotenv.Load(".env")
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrLoadEnv, err)
	}

	config := &Config{
		SentryDSN: os.Getenv("SENTRY_DSN"),
	}

	return config, nil
}
