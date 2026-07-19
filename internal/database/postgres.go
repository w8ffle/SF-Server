package database

import (
	"context"
	"fmt"
	"time"

	"github.com/bytedance/gopkg/util/logger"
	"github.com/jackc/pgx/v5/pgxpool"
)

func Connect(dsn string) (*pgxpool.Pool, error) {
	initCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pool, err := pgxpool.New(initCtx, dsn)
	if err != nil {
		logger.Errorf("failed to connect to db: %w", err)
		return nil, err
	}

	if err := pool.Ping(initCtx); err != nil {
		pool.Close()
		logger.Errorf("failed to ping db: %w", err)
		return nil, err
	}

	fmt.Println("Success connect to PostgreSQL")
	return pool, nil
}
