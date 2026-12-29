package config

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config holds the settings needed to start the application.
type Config struct {
	AppPort               int
	DatabaseURL           string
	DBAutoMigrate         bool
	SwaggerEnabled        bool
	AdminSeederEnabled    bool
	AdminName             string
	AdminEmail            string
	AdminPassword         string
	JWTSecret             string
	JWTExpiration         time.Duration
	MidtransEnabled       bool
	MidtransServerKey     string
	DBPingTimeout         time.Duration
	HTTPReadHeaderTimeout time.Duration
	HTTPReadTimeout       time.Duration
	HTTPWriteTimeout      time.Duration
	HTTPIdleTimeout       time.Duration
	HTTPShutdownTimeout   time.Duration
}

// Load reads and validates settings from the process environment.
func Load() (Config, error) {
	port := strings.TrimSpace(os.Getenv("APP_PORT"))
	if port == "" {
		return Config{}, errors.New("APP_PORT is required")
	}

	portNumber, err := strconv.ParseUint(port, 10, 16)
	if err != nil || portNumber == 0 {
		return Config{}, errors.New("APP_PORT must be an integer from 1 to 65535")
	}

	databaseURL := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	if databaseURL == "" {
		return Config{}, errors.New("DATABASE_URL is required")
	}
	if !validDatabaseURL(databaseURL) {
		// URL parser errors can contain the full URL, including credentials.
		return Config{}, errors.New("DATABASE_URL must be a valid PostgreSQL URL with a host and database name")
	}

	cfg := Config{AppPort: int(portNumber), DatabaseURL: databaseURL}
	if value, present := os.LookupEnv("DB_AUTO_MIGRATE"); present {
		enabled, err := strconv.ParseBool(strings.TrimSpace(value))
		if err != nil {
			return Config{}, errors.New("DB_AUTO_MIGRATE must be true or false")
		}
		cfg.DBAutoMigrate = enabled
	}

	if value, present := os.LookupEnv("SWAGGER_ENABLED"); present {
		enabled, err := strconv.ParseBool(strings.TrimSpace(value))
		if err != nil {
			return Config{}, errors.New("SWAGGER_ENABLED must be true or false")
		}
		cfg.SwaggerEnabled = enabled
	}

	if value, present := os.LookupEnv("ADMIN_SEEDER_ENABLED"); present {
		enabled, err := strconv.ParseBool(strings.TrimSpace(value))
		if err != nil {
			return Config{}, errors.New("ADMIN_SEEDER_ENABLED must be true or false")
		}
		cfg.AdminSeederEnabled = enabled
	}
	if cfg.AdminSeederEnabled {
		cfg.AdminName = os.Getenv("ADMIN_NAME")
		cfg.AdminEmail = os.Getenv("ADMIN_EMAIL")
		cfg.AdminPassword = os.Getenv("ADMIN_PASSWORD")
		if strings.TrimSpace(cfg.AdminName) == "" || strings.TrimSpace(cfg.AdminEmail) == "" || cfg.AdminPassword == "" {
			return Config{}, errors.New("ADMIN_NAME, ADMIN_EMAIL, and ADMIN_PASSWORD are required when the Admin seeder is enabled")
		}
	}

	cfg.JWTSecret = os.Getenv("JWT_SECRET")
	{
		if strings.TrimSpace(cfg.JWTSecret) == "" {
			return Config{}, errors.New("JWT_SECRET is required")
		}
		expiration, err := time.ParseDuration(strings.TrimSpace(os.Getenv("JWT_EXPIRATION")))
		if err != nil || expiration < time.Second {
			return Config{}, errors.New("JWT_EXPIRATION must be a duration of at least 1s")
		}
		cfg.JWTExpiration = expiration
	}

	if value, present := os.LookupEnv("MIDTRANS_ENABLED"); present {
		enabled, err := strconv.ParseBool(strings.TrimSpace(value))
		if err != nil {
			return Config{}, errors.New("MIDTRANS_ENABLED must be true or false")
		}
		cfg.MidtransEnabled = enabled
	}
	if cfg.MidtransEnabled {
		cfg.MidtransServerKey = strings.TrimSpace(os.Getenv("MIDTRANS_SERVER_KEY"))
		if cfg.MidtransServerKey == "" {
			return Config{}, errors.New("MIDTRANS_SERVER_KEY is required when Midtrans is enabled")
		}
	}

	timeouts := []struct {
		name         string
		defaultValue time.Duration
		target       *time.Duration
	}{
		{"DB_PING_TIMEOUT", 5 * time.Second, &cfg.DBPingTimeout},
		{"HTTP_READ_HEADER_TIMEOUT", 5 * time.Second, &cfg.HTTPReadHeaderTimeout},
		{"HTTP_READ_TIMEOUT", 10 * time.Second, &cfg.HTTPReadTimeout},
		{"HTTP_WRITE_TIMEOUT", 15 * time.Second, &cfg.HTTPWriteTimeout},
		{"HTTP_IDLE_TIMEOUT", 60 * time.Second, &cfg.HTTPIdleTimeout},
		{"HTTP_SHUTDOWN_TIMEOUT", 10 * time.Second, &cfg.HTTPShutdownTimeout},
	}

	for _, timeout := range timeouts {
		value, present := os.LookupEnv(timeout.name)
		if !present {
			*timeout.target = timeout.defaultValue
			continue
		}

		duration, err := time.ParseDuration(strings.TrimSpace(value))
		if err != nil || duration <= 0 {
			return Config{}, fmt.Errorf("%s must be a positive Go duration, such as 5s", timeout.name)
		}
		*timeout.target = duration
	}

	return cfg, nil
}

// validDatabaseURL checks the connection string without opening a connection.
func validDatabaseURL(value string) bool {
	databaseURL, err := url.Parse(value)
	if err != nil {
		return false
	}
	if databaseURL.Scheme != "postgres" && databaseURL.Scheme != "postgresql" {
		return false
	}
	if databaseURL.Hostname() == "" || strings.Contains(databaseURL.Hostname(), ",") ||
		strings.HasSuffix(databaseURL.Host, ":") || strings.Contains(value, "#") {
		return false
	}
	if port := databaseURL.Port(); port != "" {
		portNumber, err := strconv.ParseUint(port, 10, 16)
		if err != nil || portNumber == 0 {
			return false
		}
	}
	if strings.Count(databaseURL.EscapedPath(), "/") != 1 ||
		strings.TrimSpace(strings.TrimPrefix(databaseURL.Path, "/")) == "" {
		return false
	}

	_, err = url.ParseQuery(databaseURL.RawQuery)
	return err == nil
}
