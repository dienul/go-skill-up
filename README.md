# go-skill-up

SkillUp v3.0 is a Go backend for a class and quiz platform. The API starts after PostgreSQL connectivity is verified and exposes a small HTTP liveness check.

## Run locally in GoLand

Use Go 1.26 or newer and open the project root in GoLand.

1. Copy `.env.example` to `.env` if you do not already have one. Set `APP_PORT` and the local development `DATABASE_URL` for `skillup_dev`. Keep real credentials only in the ignored `.env` or in the process environment.
2. In **Run > Edit Configurations**, add a **Go Build** configuration. Set **Run kind** to **Package**, **Package path** to `go-skill-up/cmd/api`, and **Working directory** to the project root, where `go.mod` and `.env` live. Enable **Run after build**.
3. Select that configuration and click **Run**. The working directory also applies if you create a configuration from the gutter beside `main`.

The application loads optional `.env` values before validating configuration. Existing process environment values take precedence. Normal local development needs no manual PowerShell setup. If all required values are supplied by the process, the application also runs without an `.env` file.

You can also run the application from the project root with `go run ./cmd/api`. Visit `http://localhost:8080/health` if you use the example port. The expected HTTP 200 response is `{"success":true,"data":{"status":"ok"}}`. This endpoint reports HTTP liveness. PostgreSQL is checked at startup. In a terminal, press Ctrl+C to let HTTP requests drain before the pool closes.

[GoLand Go Build configuration](https://www.jetbrains.com/help/go/go-build.html)

## Local configuration

You can override local settings with process environment variables. Here are optional PowerShell overrides from the repository root. If Go is configured only in GoLand, add the selected SDK's `bin` directory to your PowerShell `PATH` before running these commands.

```powershell
go version
$env:APP_PORT = '8080'
$env:DATABASE_URL = 'postgresql://skillup_local:replace_me@localhost:5432/skillup_dev?sslmode=disable'
$env:DB_PING_TIMEOUT = '5s'
```

The credentials above are placeholders. `.env.example` lists all settings for reference. Configuration reads the process environment after the application loads its optional local file. Use `sslmode=disable` only for a disposable database on your machine. URL-encode special characters in real credentials before placing them in the URL.

| Variable | Required or default | Purpose |
| --- | --- | --- |
| `APP_PORT` | Required | HTTP listener port from 1 to 65535. |
| `DATABASE_URL` | Required | `postgres://` or `postgresql://` URL with one host and a database name. An optional port must be from 1 to 65535. |
| `DB_PING_TIMEOUT` | `5s` | Maximum time for the startup database ping. |
| `HTTP_READ_HEADER_TIMEOUT` | `5s` | Maximum time to read request headers. |
| `HTTP_READ_TIMEOUT` | `10s` | Maximum time to read a request, including its body. |
| `HTTP_WRITE_TIMEOUT` | `15s` | Maximum time to write an HTTP response. |
| `HTTP_IDLE_TIMEOUT` | `60s` | Maximum wait for the next request on a keep-alive connection. |
| `HTTP_SHUTDOWN_TIMEOUT` | `10s` | Maximum time to drain HTTP requests during shutdown. |

Timeout overrides must be positive Go durations such as `500ms`, `5s`, or `1m`. Unset timeout variables use the defaults. To remove an override from the current PowerShell session, run `Remove-Item Env:DB_PING_TIMEOUT`.

Unit tests do not need a running database. The PostgreSQL integration test requires a separate test URL.

```powershell
go fmt ./...
go vet ./...
go test ./...
```

## PostgreSQL connectivity testing

The database initializer takes `DatabaseURL` and `DBPingTimeout` from the configuration returned by `config.Load()`. Pass them to `database.OpenPostgres(ctx, cfg.DatabaseURL, cfg.DBPingTimeout)`. On success, the caller closes the returned pool when finished.

The pool starts with 5 open connections at most, 2 idle connections at most, a 30-minute connection lifetime, and a 5-minute idle lifetime.

The integration test reads `TEST_DATABASE_URL` from the test process environment. It never falls back to the development `DATABASE_URL`. Keep this variable in a separate Go Test configuration or set it only in the terminal running the integration test. If a test database is already available, use its dedicated role. Otherwise, after separate approval for database setup, connect as a local PostgreSQL administrator and run the following in `psql`:

```sql
CREATE ROLE skillup_test_runner LOGIN;
\password skillup_test_runner
CREATE DATABASE skillup_test OWNER skillup_test_runner;
```

From PowerShell, replace the placeholder with the URL-encoded test password and use the local server port:

```powershell
$env:TEST_DATABASE_URL = 'postgresql://skillup_test_runner:replace_me@127.0.0.1:5432/skillup_test?sslmode=disable'
go test -count=1 -v ./internal/database -run '^TestOpenPostgresIntegration$'
Remove-Item Env:TEST_DATABASE_URL
```

Use an explicit loopback IP and port with a database name ending in `_test`. The integration test uses the dedicated test URL, verifies the database name, and runs only read-only checks. Without `TEST_DATABASE_URL`, the integration test is skipped.
