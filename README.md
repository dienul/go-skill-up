# go-skill-up

SkillUp v3.0 is a Go backend for a class and quiz platform. Stage 1.1 establishes the Go module and validates application configuration.

## Local configuration

Use Go 1.26 or newer. Set process environment variables in PowerShell from the repository root. If Go is configured only in GoLand, add the selected SDK's `bin` directory to your PowerShell `PATH` before running these commands.

```powershell
go version
$env:APP_PORT = '8080'
$env:DATABASE_URL = 'postgresql://skillup_local:replace_me@localhost:5432/skillup_dev?sslmode=disable'
$env:DB_PING_TIMEOUT = '5s'
```

The credentials above are placeholders. `.env.example` lists all settings for reference. Configuration reads the process environment, so copying the file alone does not set any variables. Use `sslmode=disable` only for a disposable database on your machine. URL-encode special characters in real credentials before placing them in the URL.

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

Stage 1.1 checks the format of `DATABASE_URL`. The tests do not need a running database.

```powershell
go fmt ./...
go vet ./...
go test ./...
```

## PostgreSQL connectivity testing

The database initializer takes `DatabaseURL` and `DBPingTimeout` from the configuration returned by `config.Load()`. Pass them to `database.OpenPostgres(ctx, cfg.DatabaseURL, cfg.DBPingTimeout)`. On success, the caller closes the returned pool when finished.

The pool starts with 5 open connections at most, 2 idle connections at most, a 30-minute connection lifetime, and a 5-minute idle lifetime.

The integration test requires a dedicated local PostgreSQL database. If a test database is already available, use its dedicated role. Otherwise, after separate approval for database setup, connect as a local PostgreSQL administrator and run the following in `psql`:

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
