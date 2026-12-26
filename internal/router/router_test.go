package router

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestRoutes(t *testing.T) {
	engine, err := New()
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name      string
		path      string
		status    int
		success   bool
		health    string
		errorCode string
	}{
		{"health", "/health", http.StatusOK, true, "ok", ""},
		{"unknown route", "/unknown", http.StatusNotFound, false, "", "NOT_FOUND"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, test.path, nil)
			response := httptest.NewRecorder()
			engine.ServeHTTP(response, request)

			if response.Code != test.status {
				t.Fatalf("expected status %d, got %d", test.status, response.Code)
			}

			var body struct {
				Success bool
				Data    struct{ Status string }
				Error   struct{ Code string }
			}
			if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
			if body.Success != test.success || body.Data.Status != test.health || body.Error.Code != test.errorCode {
				t.Error("response did not match the expected JSON envelope")
			}
		})
	}
}

func TestPanicRecoveryKeepsSensitiveValuesOutOfLogs(t *testing.T) {
	var logs bytes.Buffer
	previousLogger := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logs, nil)))
	t.Cleanup(func() { slog.SetDefault(previousLogger) })

	engine, err := New()
	if err != nil {
		t.Fatal(err)
	}
	engine.GET("/panic", func(_ *gin.Context) {
		panic("private-panic-value")
	})

	request := httptest.NewRequest(http.MethodGet, "/panic?token=private-query-value", nil)
	request.Header.Set("X-Private", "private-header-value")
	response := httptest.NewRecorder()
	engine.ServeHTTP(response, request)

	if response.Code != http.StatusInternalServerError {
		t.Fatalf("expected status 500, got %d", response.Code)
	}
	if !strings.Contains(response.Body.String(), "INTERNAL_ERROR") {
		t.Error("expected a generic error envelope")
	}
	if !strings.Contains(logs.String(), "HTTP handler panicked") || !strings.Contains(logs.String(), "HTTP request") {
		t.Error("expected safe recovery and request logs")
	}
	for _, value := range []string{"private-panic-value", "private-query-value", "private-header-value"} {
		if strings.Contains(logs.String(), value) || strings.Contains(response.Body.String(), value) {
			t.Error("logs or response contained a sensitive value")
		}
	}
}
