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
