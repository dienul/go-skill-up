package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

const (
	maxOpenConnections    = 5
	maxIdleConnections    = 2
	connectionMaxLifetime = 30 * time.Minute
	connectionMaxIdleTime = 5 * time.Minute
)

// OpenPostgres opens and checks one pool shared by GORM and database/sql.
// The caller closes the pool after a successful return.
func OpenPostgres(ctx context.Context, databaseURL string, pingTimeout time.Duration) (*gorm.DB, *sql.DB, error) {
	if strings.TrimSpace(databaseURL) == "" {
		return nil, nil, errors.New("DATABASE_URL is required")
	}
	if pingTimeout <= 0 {
		return nil, nil, errors.New("DB_PING_TIMEOUT must be positive")
	}
	if err := ctx.Err(); err != nil {
		return nil, nil, fmt.Errorf("PostgreSQL startup canceled: %w", err)
	}

	// Use the explicit, bounded ping below and keep raw driver errors out of logs.
	db, err := gorm.Open(postgres.Open(databaseURL), &gorm.Config{
		DisableAutomaticPing: true,
		Logger:               logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		return nil, nil, errors.New("could not initialize PostgreSQL; check DATABASE_URL")
	}

	pool, err := db.DB()
	if err != nil {
		return nil, nil, errors.New("could not get the PostgreSQL connection pool")
	}
	pool.SetMaxOpenConns(maxOpenConnections)
	pool.SetMaxIdleConns(maxIdleConnections)
	pool.SetConnMaxLifetime(connectionMaxLifetime)
	pool.SetConnMaxIdleTime(connectionMaxIdleTime)

	pingContext, cancel := context.WithTimeout(ctx, pingTimeout)
	defer cancel()
	if err := pool.PingContext(pingContext); err != nil {
		// Keep the ping failure as the startup error while releasing the pool.
		_ = pool.Close()
		if contextError := pingContext.Err(); contextError != nil {
			return nil, nil, fmt.Errorf("PostgreSQL ping failed: %w", contextError)
		}
		return nil, nil, errors.New("could not reach PostgreSQL; check the server and DATABASE_URL settings")
	}

	return db, pool, nil
}
