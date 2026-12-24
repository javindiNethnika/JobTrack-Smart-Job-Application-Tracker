# JobTrack

JobTrack is a job application tracker. This initial project phase sets up the Go
service, PostgreSQL, environment-based configuration, database models and
migrations, and a database-aware health endpoint.

## Requirements

- Go 1.27 or newer
- Docker Desktop with Docker Compose

## Run locally

1. Copy the example environment file and set a private local database password:

   ```powershell
   Copy-Item .env.example .env
   ```

2. Start PostgreSQL:

   ```powershell
   docker compose --env-file .env up -d postgres
   ```

3. Load the local settings into this PowerShell process and start the API (it
   creates or updates the schema on startup):

   ```powershell
   Get-Content .env | ForEach-Object {
     if ($_ -match '^\s*([^#=]+)=(.*)$') {
       [Environment]::SetEnvironmentVariable($matches[1], $matches[2], 'Process')
     }
   }
   go run ./backend/cmd/server
   ```

4. Check API and database readiness:

   ```powershell
   Invoke-RestMethod http://localhost:8080/healthz
   ```

   A healthy response is `{"database":"ok","status":"ok"}`.

Run the backend tests with:

```powershell
go test ./...
```

Stop PostgreSQL with `docker compose --env-file .env down`. To remove the local
database volume as well, use `docker compose --env-file .env down -v`.

## Configuration

All settings are read from environment variables. `.env.example` documents the
local values; the application does not load `.env` itself. Compose reads `.env`
when passed with `--env-file`, and the API process inherits variables exported
in the shell as shown above.

| Variable | Description | Default |
| --- | --- | --- |
| `APP_ENV` | Runtime environment (`development` or `production`) | `development` |
| `SERVER_ADDR` | HTTP listen address | `:8080` |
| `DB_HOST` | PostgreSQL hostname | `localhost` |
| `DB_PORT` | PostgreSQL port | `5432` |
| `DB_USER` | Database user | `jobtrack` |
| `DB_PASSWORD` | Database password; required | — |
| `DB_NAME` | Database name | `jobtrack` |
| `DB_SSLMODE` | PostgreSQL TLS mode | `disable` |

The database URL is assembled with URL-escaped credentials and uses UTC.
Uploaded files and secrets are not stored in the repository.
