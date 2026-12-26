package database

import (
	"context"
	"database/sql"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"gorm.io/gorm"

	"go-skill-up/internal/config"
)

func openTestPostgres(t *testing.T) (*gorm.DB, *sql.DB, string) {
	t.Helper()
	testDatabaseURL := strings.TrimSpace(os.Getenv("TEST_DATABASE_URL"))
	if testDatabaseURL == "" {
		t.Skip("TEST_DATABASE_URL is unset; provide a dedicated local PostgreSQL test database")
	}

	target, err := url.Parse(testDatabaseURL)
	if err != nil {
		t.Fatal("TEST_DATABASE_URL is not a valid URL")
	}
	host := target.Hostname()
	databaseName := strings.TrimPrefix(target.Path, "/")
	if (target.Scheme != "postgres" && target.Scheme != "postgresql") ||
		(host != "127.0.0.1" && host != "::1") || target.Port() == "" ||
		target.User == nil || target.User.Username() == "" ||
		!strings.HasSuffix(databaseName, "_test") || strings.Contains(databaseName, "/") {
		t.Fatal("TEST_DATABASE_URL must name a loopback PostgreSQL server, port, test role, and database ending in _test")
	}

	options, err := url.ParseQuery(target.RawQuery)
	if err != nil {
		t.Fatal("TEST_DATABASE_URL has invalid query parameters")
	}
	// Keep URL options from overriding the checked host, role, or database.
	for name := range options {
		if name != "sslmode" {
			t.Fatal("TEST_DATABASE_URL allows only the sslmode query option")
		}
	}
	t.Setenv("PGSERVICE", "")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	t.Setenv("APP_PORT", "8080")
	t.Setenv("DATABASE_URL", testDatabaseURL)
	t.Setenv("DB_PING_TIMEOUT", "5s")
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}

	db, pool, err := OpenPostgres(ctx, cfg.DatabaseURL, cfg.DBPingTimeout)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = pool.Close() })

	var connectedDatabase string
	err = pool.QueryRowContext(ctx, "SELECT current_database()").Scan(&connectedDatabase)
	if err != nil || connectedDatabase != databaseName {
		t.Fatal("could not confirm the connection uses the dedicated test database")
	}

	return db, pool, connectedDatabase
}

func TestOpenPostgresIntegration(t *testing.T) {
	db, pool, _ := openTestPostgres(t)
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()

	gormPool, err := db.DB()
	if err != nil || gormPool != pool {
		t.Fatal("GORM and database/sql must share one connection pool")
	}
	if pool.Stats().MaxOpenConnections != maxOpenConnections {
		t.Errorf("expected the pool to allow %d open connections", maxOpenConnections)
	}

	var value int
	err = db.WithContext(ctx).Raw("SELECT 1").Scan(&value).Error
	if err != nil || value != 1 {
		t.Fatal("expected SELECT 1 to succeed through GORM")
	}

	if err := pool.Close(); err != nil {
		t.Fatal("could not close the PostgreSQL pool")
	}
	if err := pool.PingContext(ctx); err == nil {
		t.Fatal("expected ping on a closed pool to fail")
	}
}
