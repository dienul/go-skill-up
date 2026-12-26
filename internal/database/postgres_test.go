package database

import (
	"context"
	"errors"
	"net"
	"strings"
	"testing"
	"time"
)

func TestOpenPostgresRejectsInvalidSettings(t *testing.T) {
	tests := []struct {
		name        string
		databaseURL string
		timeout     time.Duration
		message     string
	}{
		{
			name:    "empty URL",
			timeout: time.Second,
			message: "DATABASE_URL is required",
		},
		{
			name:        "nonpositive timeout",
			databaseURL: "postgresql://test_user@127.0.0.1:5432/skillup_test",
			message:     "DB_PING_TIMEOUT must be positive",
		},
		{
			name:        "driver rejects malformed URL",
			databaseURL: "postgresql://private_user:private_password%ZZ@127.0.0.1:5432/skillup_test",
			timeout:     time.Second,
			message:     "could not initialize PostgreSQL",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			db, pool, err := OpenPostgres(context.Background(), test.databaseURL, test.timeout)

			if err == nil {
				t.Fatal("expected an error")
			}
			if db != nil || pool != nil {
				t.Error("failed initialization returned a database handle")
			}
			if !strings.Contains(err.Error(), test.message) {
				t.Error("error did not identify the invalid setting or initialization failure")
			}
			if strings.Contains(err.Error(), "private_user") || strings.Contains(err.Error(), "private_password") {
				t.Error("error exposed database credentials")
			}
		})
	}
}

func TestOpenPostgresHonorsCanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	db, pool, err := OpenPostgres(ctx, "postgresql://test_user@127.0.0.1:5432/skillup_test", time.Second)

	if !errors.Is(err, context.Canceled) {
		t.Error("expected the canceled context error")
	}
	if db != nil || pool != nil {
		t.Error("canceled startup returned a database handle")
	}
}

func TestOpenPostgresTimesOutWhenServerDoesNotRespond(t *testing.T) {
	// The listener accepts TCP handshakes but never sends a PostgreSQL response.
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	databaseURL := "postgresql://test_user@" + listener.Addr().String() + "/skillup_test?sslmode=disable"

	db, pool, err := OpenPostgres(ctx, databaseURL, 200*time.Millisecond)

	if !errors.Is(err, context.DeadlineExceeded) {
		t.Error("expected the PostgreSQL ping deadline to expire")
	}
	if ctx.Err() != nil {
		t.Error("startup reached the longer caller deadline")
	}
	if db != nil || pool != nil {
		t.Error("timed-out startup returned a database handle")
	}
}
