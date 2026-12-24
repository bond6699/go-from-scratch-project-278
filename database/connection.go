package database

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Database struct {
	Pool    *pgxpool.Pool
	Queries *Queries
}

func Connect(dbURL string) (*Database, error) {
	var connectTimeoutInSeconds = 10
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(connectTimeoutInSeconds)*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, dbURL)

	if err != nil {
		return nil, fmt.Errorf("fatal initialize database: %w", err)
	}

	db := &Database{
		Pool:    pool,
		Queries: New(pool),
	}

	err = pool.Ping(ctx)
	if err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}

	return db, nil
}
