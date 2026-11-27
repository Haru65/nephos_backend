package db_config

import (
	"context"
	"errors"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

// DBConnection creates and verifies the application's PostgreSQL connection pool.
// A local .env file is optional; production can provide variables directly.
func DBConnection(ctx context.Context) (*pgxpool.Pool, error) {
	_ = godotenv.Load()

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		return nil, errors.New("DATABASE_URL is required")
	}

	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}
	return pool, nil
}

// DB_connection is retained for compatibility with older callers.
func DB_connection() (*pgxpool.Pool, error) {
	return DBConnection(context.Background())
}
