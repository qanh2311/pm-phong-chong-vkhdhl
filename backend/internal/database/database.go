package database

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func ConnectDB(ctx context.Context) (*pgxpool.Pool, error) {
    // Lấy chuỗi kết nối từ .env
    dbURL := os.Getenv("GOOSE_DBSTRING")

if dbURL == "" {
    return nil, fmt.Errorf("GOOSE_DBSTRING is missing")
}

    // Tạo connection pool
    pool, err := pgxpool.New(ctx, dbURL)
    if err != nil {
        return nil, fmt.Errorf("create pool: %w", err)
    }

    // Kiểm tra kết nối trong tối đa 5 giây
    pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
    defer cancel()

    if err := pool.Ping(pingCtx); err != nil {
        pool.Close()
        return nil, fmt.Errorf("connect PostgreSQL: %w", err)
    }

    return pool, nil
}
