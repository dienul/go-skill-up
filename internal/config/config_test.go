package config

import (
	"os"
	"strings"
	"testing"
	"time"
)

const testDatabaseURL = "postgresql://test_user:test_password@localhost:5432/skillup_test"

func setValidEnvironment(t *testing.T) {
	t.Helper()
	t.Setenv("APP_PORT", "8080")
	t.Setenv("DATABASE_URL", testDatabaseURL)
	t.Setenv("JWT_SECRET", "test-secret-only")
	t.Setenv("JWT_EXPIRATION", "1h")

	// Make the tests independent of local environment settings.
	for _, name := range []string{
		"DB_AUTO_MIGRATE",
		"SWAGGER_ENABLED",
		"DB_PING_TIMEOUT",
		"HTTP_READ_HEADER_TIMEOUT",
		"HTTP_READ_TIMEOUT",
		"HTTP_WRITE_TIMEOUT",
		"HTTP_IDLE_TIMEOUT",
		"HTTP_SHUTDOWN_TIMEOUT",
	} {
		unsetEnvironment(t, name)
	}
}

func unsetEnvironment(t *testing.T, name string) {
	t.Helper()
	t.Setenv(name, "")
	if err := os.Unsetenv(name); err != nil {
		t.Fatal(err)
	}
}

func TestLoadValidConfiguration(t *testing.T) {
	t.Run("default timeouts", func(t *testing.T) {
		setValidEnvironment(t)

		want := Config{
			AppPort:               8080,
			DatabaseURL:           testDatabaseURL,
			JWTSecret:             "test-secret-only",
			JWTExpiration:         time.Hour,
			DBPingTimeout:         5 * time.Second,
			HTTPReadHeaderTimeout: 5 * time.Second,
			HTTPReadTimeout:       10 * time.Second,
			HTTPWriteTimeout:      15 * time.Second,
			HTTPIdleTimeout:       60 * time.Second,
			HTTPShutdownTimeout:   10 * time.Second,
		}

		got, err := Load()
		if err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Errorf("loaded configuration differs from the expected defaults")
		}
	})

	t.Run("overridden timeouts", func(t *testing.T) {
		setValidEnvironment(t)
		t.Setenv("APP_PORT", "65535")
		t.Setenv("DATABASE_URL", "postgres://user:p%40ss@[::1]/skillup_test?sslmode=disable")
		t.Setenv("DB_PING_TIMEOUT", "750ms")
		t.Setenv("HTTP_READ_HEADER_TIMEOUT", "2s")
		t.Setenv("HTTP_READ_TIMEOUT", "3s")
		t.Setenv("HTTP_WRITE_TIMEOUT", "4s")
		t.Setenv("HTTP_IDLE_TIMEOUT", "1m30s")
		t.Setenv("HTTP_SHUTDOWN_TIMEOUT", "6s")

		want := Config{
			AppPort:               65535,
			DatabaseURL:           "postgres://user:p%40ss@[::1]/skillup_test?sslmode=disable",
			JWTSecret:             "test-secret-only",
			JWTExpiration:         time.Hour,
			DBPingTimeout:         750 * time.Millisecond,
			HTTPReadHeaderTimeout: 2 * time.Second,
			HTTPReadTimeout:       3 * time.Second,
			HTTPWriteTimeout:      4 * time.Second,
			HTTPIdleTimeout:       90 * time.Second,
			HTTPShutdownTimeout:   6 * time.Second,
		}

		got, err := Load()
		if err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Errorf("loaded configuration differs from the expected overrides")
		}
	})
}

func TestLoadMissingRequiredEnvironment(t *testing.T) {
	for _, name := range []string{"APP_PORT", "DATABASE_URL"} {
		t.Run(name, func(t *testing.T) {
			setValidEnvironment(t)
			unsetEnvironment(t, name)

			_, err := Load()
			if err == nil || err.Error() != name+" is required" {
				t.Errorf("expected a required-setting error for %s, got %v", name, err)
			}
		})
	}
}

func TestLoadInvalidConfiguration(t *testing.T) {
	tests := []struct {
		name  string
		env   string
		value string
	}{
		{"zero HTTP port", "APP_PORT", "0"},
		{"negative HTTP port", "APP_PORT", "-1"},
		{"out of range HTTP port", "APP_PORT", "65536"},
		{"nonnumeric HTTP port", "APP_PORT", "abc"},
		{"wrong database scheme", "DATABASE_URL", "mysql://localhost:3306/skillup"},
		{"missing database host", "DATABASE_URL", "postgres:///skillup"},
		{"missing database name", "DATABASE_URL", "postgres://localhost:5432/"},
		{"multiple database path segments", "DATABASE_URL", "postgres://localhost/skillup/extra"},
		{"multiple database hosts", "DATABASE_URL", "postgres://host1,host2/skillup"},
		{"invalid database port", "DATABASE_URL", "postgres://localhost:65536/skillup"},
		{"empty database port", "DATABASE_URL", "postgres://localhost:/skillup"},
		{"malformed database query", "DATABASE_URL", "postgres://localhost/skillup?application_name=%ZZ"},
		{"database fragment", "DATABASE_URL", "postgres://localhost/skillup#extra"},
		{"missing duration unit", "DB_PING_TIMEOUT", "5"},
		{"negative read header timeout", "HTTP_READ_HEADER_TIMEOUT", "-1s"},
		{"zero read timeout", "HTTP_READ_TIMEOUT", "0s"},
		{"malformed write timeout", "HTTP_WRITE_TIMEOUT", "soon"},
		{"blank idle timeout", "HTTP_IDLE_TIMEOUT", " "},
		{"overflowing shutdown timeout", "HTTP_SHUTDOWN_TIMEOUT", "999999999999999999999h"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setValidEnvironment(t)
			t.Setenv(tt.env, tt.value)

			_, err := Load()
			if err == nil || !strings.Contains(err.Error(), tt.env) {
				t.Errorf("expected a validation error for %s, got %v", tt.env, err)
			}
		})
	}
}

func TestLoadDatabaseErrorsDoNotExposeCredentials(t *testing.T) {
	tests := []struct {
		name string
		dsn  string
	}{
		{"URL parser error", "postgres://private_user:private_password%ZZ@localhost/skillup"},
		{"invalid database port", "postgres://private_user:private_password@localhost:99999/skillup"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setValidEnvironment(t)
			t.Setenv("DATABASE_URL", tt.dsn)

			_, err := Load()
			if err == nil {
				t.Fatal("expected a database URL validation error")
			}
			message := err.Error()
			if !strings.Contains(message, "DATABASE_URL") {
				t.Error("error should identify DATABASE_URL")
			}
			if strings.Contains(message, "private_user") || strings.Contains(message, "private_password") {
				t.Error("error exposed database credentials")
			}
		})
	}
}

func TestLoadAutoMigrate(t *testing.T) {
	t.Run("enabled", func(t *testing.T) {
		setValidEnvironment(t)
		t.Setenv("DB_AUTO_MIGRATE", "true")

		cfg, err := Load()
		if err != nil {
			t.Fatal(err)
		}
		if !cfg.DBAutoMigrate {
			t.Error("expected AutoMigrate to be enabled")
		}
	})

	t.Run("invalid", func(t *testing.T) {
		setValidEnvironment(t)
		t.Setenv("DB_AUTO_MIGRATE", "unexpected-value")

		_, err := Load()
		if err == nil || err.Error() != "DB_AUTO_MIGRATE must be true or false" {
			t.Fatal("expected a safe error for an invalid AutoMigrate setting")
		}
	})
}

func TestLoadJWTConfiguration(t *testing.T) {
	for _, test := range []struct {
		name, secret, expiration string
		valid                    bool
	}{
		{"both absent", "", "", false},
		{"valid", "test-secret", "1h", true},
		{"missing secret", "", "1h", false},
		{"missing expiration", "test-secret", "", false},
		{"invalid expiration", "test-secret", "wrong", false},
	} {
		t.Run(test.name, func(t *testing.T) {
			setValidEnvironment(t)
			t.Setenv("JWT_SECRET", test.secret)
			t.Setenv("JWT_EXPIRATION", test.expiration)
			_, err := Load()
			if (err == nil) != test.valid {
				t.Fatal("unexpected JWT configuration result")
			}
		})
	}
}

func TestLoadSwaggerSetting(t *testing.T) {
	for _, test := range []struct {
		value   string
		enabled bool
		valid   bool
	}{
		{"true", true, true},
		{"false", false, true},
		{"invalid", false, false},
	} {
		t.Run(test.value, func(t *testing.T) {
			setValidEnvironment(t)
			t.Setenv("SWAGGER_ENABLED", test.value)
			cfg, err := Load()
			if (err == nil) != test.valid {
				t.Fatal("wrong Swagger setting validation")
			}
			if err == nil && cfg.SwaggerEnabled != test.enabled {
				t.Fatal("wrong Swagger enabled value")
			}
		})
	}
}
