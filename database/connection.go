package database

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type DBStore struct {
	Pool    *pgxpool.Pool
	Queries *Queries
}

func Connect(dbURL string, logger *slog.Logger) (*DBStore, error) {
	var connectTimeoutInSeconds = 10
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(connectTimeoutInSeconds)*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, dbURL)

	if err != nil {
		initDBErr := fmt.Errorf("fatal initialize database: %w", err)

		logger.Error("fatal connect to database", "error", initDBErr)
		return nil, initDBErr
	}

	db := &DBStore{
		Pool:    pool,
		Queries: New(pool),
	}

	err = pool.Ping(ctx)
	if err != nil {
		pool.Close()
		pingErr := fmt.Errorf("ping database: %w", err)
		logger.Error("fatal connect to database", "error", pingErr)
		return nil, pingErr
	}

	logger.Info("success connect database")
	return db, nil
}
