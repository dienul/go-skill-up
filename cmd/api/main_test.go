package main

import (
	"context"
	"errors"
	"net"
	"net/http"
	"os"
	"runtime"
	"testing"
	"time"
)

func TestLoadLocalEnv(t *testing.T) {
	t.Run("process environment takes precedence", func(t *testing.T) {
		t.Chdir(t.TempDir())
		portVariable := "APP_PORT"
		if runtime.GOOS == "windows" {
			portVariable = "app_port"
		}
		t.Setenv(portVariable, "9000")
		t.Setenv("DB_PING_TIMEOUT", "")
		if err := os.Unsetenv("DB_PING_TIMEOUT"); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(".env", []byte("APP_PORT=8080\nDB_PING_TIMEOUT=2s\n"), 0600); err != nil {
			t.Fatal(err)
		}

		if err := loadLocalEnv(); err != nil {
			t.Fatal(err)
		}
		if os.Getenv("APP_PORT") != "9000" || os.Getenv("DB_PING_TIMEOUT") != "2s" {
			t.Error("expected process values to win and missing values to load from .env")
		}
	})

	t.Run("malformed file returns a safe error", func(t *testing.T) {
		t.Chdir(t.TempDir())
		if err := os.WriteFile(".env", []byte("DATABASE_URL=\"private-value\n"), 0600); err != nil {
			t.Fatal(err)
		}
		err := loadLocalEnv()
		if err == nil || err.Error() != "could not load .env" {
			t.Error("expected a safe error without .env contents")
		}
	})
}

func TestRunRejectsInvalidConfiguration(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("APP_PORT", "")

	err := run(context.Background())
	if err == nil || err.Error() != "APP_PORT is required" {
		t.Error("expected configuration validation to report the missing port")
	}
}

func TestRunReportsDatabaseConnectionFailure(t *testing.T) {
	t.Chdir(t.TempDir())
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()

	t.Setenv("APP_PORT", "8080")
	t.Setenv("DATABASE_URL", "postgresql://test_user@"+listener.Addr().String()+"/skillup_test?sslmode=disable")
	t.Setenv("DB_PING_TIMEOUT", "200ms")
	t.Setenv("JWT_SECRET", "test-secret")
	t.Setenv("JWT_EXPIRATION", "1h")

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := run(ctx); !errors.Is(err, context.DeadlineExceeded) || ctx.Err() != nil {
		t.Error("expected the database ping to time out before the application starts HTTP")
	}
}

func TestServeShutdown(t *testing.T) {
	tests := []struct {
		name          string
		timeout       time.Duration
		expectTimeout bool
	}{
		{"in-flight request drains", 2 * time.Second, false},
		{"stalled request is closed after the deadline", 100 * time.Millisecond, true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			listener, err := net.Listen("tcp", "127.0.0.1:0")
			if err != nil {
				t.Fatal(err)
			}
			defer listener.Close()

			requestStarted := make(chan struct{})
			finishRequest := make(chan struct{})
			shutdownStarted := make(chan struct{})

			server := &http.Server{
				Handler: http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
					close(requestStarted)
					select {
					case <-finishRequest:
						writer.WriteHeader(http.StatusOK)
					case <-request.Context().Done():
					}
				}),
			}
			defer server.Close()
			server.RegisterOnShutdown(func() { close(shutdownStarted) })

			ctx, stop := context.WithCancel(context.Background())
			defer stop()
			testCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()

			serverDone := make(chan error, 1)
			go func() { serverDone <- serve(ctx, server, listener, test.timeout) }()

			request, err := http.NewRequestWithContext(testCtx, http.MethodGet, "http://"+listener.Addr().String(), nil)
			if err != nil {
				t.Fatal(err)
			}
			client := &http.Client{}
			defer client.CloseIdleConnections()
			requestDone := make(chan error, 1)
			go func() {
				response, err := client.Do(request)
				if err != nil {
					requestDone <- err
					return
				}
				defer response.Body.Close()
				if response.StatusCode != http.StatusOK {
					requestDone <- errors.New("unexpected HTTP status")
					return
				}
				requestDone <- nil
			}()

			select {
			case <-requestStarted:
			case <-testCtx.Done():
				t.Fatal("HTTP server did not start serving")
			}
			stop()

			select {
			case <-shutdownStarted:
			case <-testCtx.Done():
				t.Fatal("HTTP shutdown did not start")
			}
			if !test.expectTimeout {
				close(finishRequest)
			}

			select {
			case err := <-serverDone:
				if test.expectTimeout && !errors.Is(err, context.DeadlineExceeded) {
					t.Errorf("expected shutdown deadline error, got %v", err)
				}
				if !test.expectTimeout && err != nil {
					t.Errorf("expected a clean shutdown, got %v", err)
				}
			case <-testCtx.Done():
				t.Fatal("HTTP server did not stop")
			}

			select {
			case err := <-requestDone:
				if test.expectTimeout && err == nil {
					t.Error("expected the stalled request to be interrupted")
				}
				if !test.expectTimeout && err != nil {
					t.Errorf("expected the active request to finish, got %v", err)
				}
			case <-testCtx.Done():
				t.Fatal("HTTP request did not finish")
			}
		})
	}
}
