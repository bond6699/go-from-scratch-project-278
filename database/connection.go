package database

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

var errInitDatabase = errors.New("fatal initialize database")

type Database struct {
	Pool    *pgxpool.Pool
	Queries *Queries
}

func Connect(dbURL string) (*Database, error) {
	ctx := context.Background()

	pool, err := pgxpool.New(ctx, dbURL)

	if err != nil {
		return nil, fmt.Errorf("%w: %w", errInitDatabase, err)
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
