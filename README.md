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
| `DB_AUTO_MIGRATE` | `false` | Run GORM AutoMigrate on the `DATABASE_URL` database after the PostgreSQL ping and before HTTP startup. It creates missing tables. |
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

## PostgreSQL connectivity testing (optional, deferred)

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

Use an explicit loopback IP and port with a database name ending in `_test`. The connectivity test verifies the dedicated test database with read-only checks. User integration tests roll back their fixtures. Without `TEST_DATABASE_URL`, the integration test is skipped.

## GORM AutoMigrate

The eight tables come from the GORM models in `internal/models`. No SQL files or migration CLI are needed.

1. Create an empty local `skillup_dev` database if you do not have one.
2. Set `DATABASE_URL` and `DB_AUTO_MIGRATE=true` in `.env`.
3. Run `main.go`. GORM creates the missing tables before the HTTP server starts.

`DB_AUTO_MIGRATE` is off when omitted. When it is on, GORM migrates whichever database `DATABASE_URL` points to, so check the URL first and keep the setting off outside local development.

If a step fails, the application stops before HTTP starts. Tables created before the error stay in place. Fix the error and run the application again.

For unit tests, leave `TEST_DATABASE_URL` unset. Database integration tests are deferred and require a dedicated test database.

```powershell
Remove-Item Env:TEST_DATABASE_URL -ErrorAction SilentlyContinue
go test -count=1 -v ./...
```

## Admin seeder

The seeder is disabled by default. To create the first Admin during a separately approved local run, set these values in the ignored local `.env` file or the GoLand Run configuration, then start the API from the project root:

```dotenv
ADMIN_SEEDER_ENABLED=true
ADMIN_NAME=Local Admin
ADMIN_EMAIL=admin@example.com
ADMIN_PASSWORD=replace_with_a_private_password
```

Replace the example values before use. The app validates these settings, normalizes the email, hashes the password, and creates the Admin after migration and before HTTP starts. Later starts leave an existing Admin and its password unchanged. An email already used by a Student stops startup with a safe error. Disable the flag after initial creation. Process environment values take precedence over `.env`. Never commit real seeder credentials.

For manual verification after approval, start the app and check the Admin row using a read-only database query. Confirm `role = 'admin'` and that `password_hash` begins with a bcrypt prefix without printing its value. Restart the app with the same settings and confirm the row count and password hash remain unchanged.

## JWT configuration

Set `JWT_SECRET` to a private, unpredictable value and `JWT_EXPIRATION` to a positive Go duration such as `1h` in the ignored local `.env` file. The example file contains a placeholder, so replace it before using tokens. Existing process environment values take precedence. Application startup now requires both settings and validates the duration. The utility signs HS256 tokens with a user ID, role, issue time, and expiration. Login and authentication middleware will use it in later substages.

## Midtrans Sandbox configuration

Midtrans is disabled by default, and the application starts without credentials. To enable it, set these values in the ignored local `.env`:

| Variable | Required or default | Purpose |
| --- | --- | --- |
| `MIDTRANS_ENABLED` | `false` | Turn on Midtrans configuration. |
| `MIDTRANS_SERVER_KEY` | Required when enabled | Server Key from the Midtrans dashboard in Sandbox mode. |

The client in `internal/integration/midtrans` always uses the Sandbox. Never commit the Server Key or use a Production key. Midtrans accepts whole Rupiah only, so an amount such as `150000.50` is rejected instead of rounded.

No endpoint uses Midtrans yet. Enabling it currently only checks that the Server Key is set.

## Manual authentication check

After setting real local values in the ignored `.env`, start the API from the project root. The Admin seeder is disabled unless `ADMIN_SEEDER_ENABLED=true`; enable it only for an approved local run, then turn it off. In Postman, send `POST http://localhost:8080/api/v1/auth/register` with JSON `{"name":"Student Demo","email":"student@example.com","password":"example-password"}` to create a Student. Send `POST http://localhost:8080/api/v1/auth/login` with `{"email":"student@example.com","password":"example-password"}` to obtain a Bearer token. After the Admin account exists, log in through the same endpoint using its private credentials. An unknown email and a wrong password both return `401 INVALID_CREDENTIALS`. Use an email you are comfortable saving in the development database. No automated test writes to `skillup_dev`.

## Swagger documentation

The generated Swagger 2.0 files are in `docs/`. They describe `GET /health`, `POST /api/v1/auth/register`, and `POST /api/v1/auth/login`. Bearer JWT is defined for future protected routes. The current three endpoints remain public.

Set `SWAGGER_ENABLED=true` in the ignored local `.env` or GoLand Run configuration to serve `http://localhost:8080/swagger/index.html`. The default is `false`. Process environment values take precedence over `.env`. Disable the UI outside environments where API documentation is explicitly wanted.

After editing endpoint comments or DTOs, regenerate the files from the project root. Install the pinned generator once with:

```powershell
go install github.com/swaggo/swag/cmd/swag@v1.16.6
swag init -g main.go -d cmd/api,internal/handler,internal/router,internal/dto -o docs --parseDependency --parseInternal
```

If `swag` is not on your PowerShell PATH, run the same command through Go:

```powershell
go run github.com/swaggo/swag/cmd/swag@v1.16.6 init -g main.go -d cmd/api,internal/handler,internal/router,internal/dto -o docs --parseDependency --parseInternal
```

Use private local credentials when trying register or login in Swagger UI. The committed specification contains no working passwords, token values, or signing secrets.
