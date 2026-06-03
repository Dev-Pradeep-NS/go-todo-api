# Go Todo API

REST API for user registration, JWT login, and per-user todo CRUD. Built with a **handler → service → repository** layout, PostgreSQL, and `database/sql` with the pgx driver.

## Features

- User **register** and **login** (bcrypt passwords, HS256 JWTs)
- Todo **CRUD** scoped to the authenticated user (`user_id` from JWT)
- SQL migrations for `users` and `todos`
- Global middleware: recovery, structured request logging, CORS
- Path parameters on todo routes (`GET /todos/{id}`)
- Sample requests in `api.http` (default port **8090**)

## Architecture

```
HTTP request
    ↓
middleware.Chain(Recovery → Logging → CORS)
    ↓
http.ServeMux routes
    ↓
handler     — JSON decode/encode, status codes, auth context
    ↓
service     — validation, ownership checks, password hashing
    ↓
repository  — SQL against PostgreSQL
    ↓
models      — User, Todo structs
```

| Layer | Package | Role |
|-------|---------|------|
| Entry | `cmd/server` | Wire config, DB, repos, services, handlers, routes |
| Config | `internal/config` | Load `.env`, server port, JWT secret, CORS |
| DB | `internal/database` | Open and ping PostgreSQL |
| Auth | `internal/auth` | Generate and validate JWTs |
| HTTP | `internal/handler` | REST handlers for users and todos |
| Business | `internal/service` | Register, login, todo rules |
| Data | `internal/repository` | INSERT/SELECT/UPDATE/DELETE |
| Shared | `internal/models`, `internal/utils` | Types and JSON/password helpers |
| Cross-cutting | `internal/middleware` | Auth, logging, recovery, CORS, chain |

## Prerequisites

- **Go** 1.26+ (see `go.mod`)
- **PostgreSQL** (local install or via `docker-compose.yml`)
- Database `tododb` created (or match your Postgres setup)
- Migrations via Makefile (`go run` wrapper; no separate migrate install)

## Environment variables

Copy `.env.example` to `.env` in the project root. The server loads it with `godotenv` on startup. The Makefile `include`s `.env` for migration commands.

| Variable | Required | Description |
|----------|----------|-------------|
| `SERVER_PORT` or `PORT` | Yes | HTTP listen port (e.g. `8090`). |
| `JWT_SECRET` | Yes | Secret for signing and validating JWTs. |
| `CORS_ALLOWED_ORIGINS` | No | Comma-separated origins (default `*`). |
| `CORS_ALLOWED_METHODS` | No | Comma-separated methods override. |
| `CORS_ALLOWED_HEADERS` | No | Comma-separated headers override. |
| `DB_HOST` | Migrations | Postgres host (Makefile / migrate). |
| `DB_PORT` | Migrations | Postgres port. |
| `DB_USER` | Migrations | Postgres user. |
| `DB_PASSWORD` | Migrations | Postgres password. |
| `DB_NAME` | Migrations | Database name (e.g. `tododb`). |

The running API reads **server port, JWT, and CORS** from `.env`. Postgres connection settings for the app are set in `internal/config/config.go` (`localhost:5432`, user `postgres`, database `tododb`). Keep those aligned with your instance, or extend `config.Load` to use `DB_*`.

## PostgreSQL with Docker

```bash
docker compose up -d
```

This starts Postgres 14 on `127.0.0.1:5432` with user/password `postgres` (see `docker-compose.yml`). Create the database if needed, then run migrations.

## Database migrations

Migrations live in `migrations/` and use [golang-migrate](https://github.com/golang-migrate/migrate).

```bash
make migrate-up
make migrate-down
make migrate-create name=your_migration_name
```

Ensure `.env` defines `DB_*` so `DATABASE_URL` in the Makefile resolves correctly.

## Run the server

```bash
go run ./cmd/server
```

The server logs `server starting` with `addr` (e.g. `:8090`). `GET /` returns a plain text welcome message.

```bash
go build -o bin/server ./cmd/server
```

## Development with hot reload

Local development uses [Air](https://github.com/air-verse/air) to watch `.go` files, rebuild `./cmd/server`, and restart the process when you save changes. Configuration lives in `.air.toml` (build output goes to `tmp/`).

**Option 1 — Makefile (no global install):**

```bash
make dev
```

This runs Air via `go run` (same pattern as the migration targets).

**Option 2 — install Air on your PATH:**

```bash
go install github.com/air-verse/air@latest
air
```

You need a `.env` file in the project root (same as `go run ./cmd/server`). Air loads it when the server starts.

On startup you should see Air’s banner, then `INFO server starting addr=:8090`. Edit any file under `internal/` or `cmd/` and Air will print `building...` / `running...` again.

**Port already in use:** If you see `listen tcp :8090: bind: address already in use`, another process is already bound to `SERVER_PORT` (often a previous `go run` or `air` session). Stop that process, or change `SERVER_PORT` in `.env` and restart `make dev` or `air`.

## API endpoints

Base URL: `http://localhost:<SERVER_PORT>` (8090 in `api.http`).

| Method | Path | Auth | Description |
|--------|------|------|-------------|
| `GET` | `/` | No | Welcome message |
| `POST` | `/register` | No | Create account (`name`, `email`, `password`) |
| `POST` | `/login` | No | Returns `{ "token", "user" }` |
| `POST` | `/todos` | Bearer JWT | Create todo (`title`, `description`, optional `completed`) |
| `GET` | `/todos` | Bearer JWT | List current user's todos |
| `GET` | `/todos/{id}` | Bearer JWT | Get one todo (403 if not owned) |
| `PUT` | `/todos/{id}` | Bearer JWT | Update `title`, `description`, `completed` |
| `DELETE` | `/todos/{id}` | Bearer JWT | Delete todo |

Protected routes:

```http
Authorization: Bearer <token from /login>
```

Request and response bodies are JSON. Errors use `{ "error": "message" }`. JWTs expire after 24 hours.

## Middleware

Applied to all routes via `middleware.Chain` in `cmd/server/main.go` (outermost first):

1. **Recovery** — Catches panics, logs them, returns HTTP 500.
2. **Logging** — Logs method, path, status, and duration with `slog`.
3. **CORS** — Sets `Access-Control-*` headers; handles `OPTIONS` preflight.

Todo routes also use **RequireAuth**, which validates the JWT and stores `user_id` in the request context.

## Trying requests with `api.http`

1. Set `@baseUrl` to match your `SERVER_PORT` (default `http://localhost:8090`).
2. Run **Register** for a test user (or use an existing account).
3. Run **Login** — the response is named `login` for variable substitution.
4. Todo requests use `Authorization: Bearer {{login.response.body.$.token}}`.

Re-run **Login** when the token expires.

## Project layout

```
cmd/server/main.go          # Entry point, routes, middleware chain
internal/
  config/                   # .env loading
  database/                 # PostgreSQL connection
  auth/                     # JWT generate/validate
  middleware/               # Auth, logging, recovery, CORS, chain
  handler/                  # HTTP handlers
  service/                  # Business logic
  repository/               # SQL access
  models/                   # User, Todo
  utils/                    # JSON responses, bcrypt
migrations/                 # SQL up/down files
api.http                    # Manual API examples
Makefile                    # dev, migrate-up, migrate-down, migrate-create
.air.toml                   # Air hot-reload settings
docker-compose.yml          # PostgreSQL for local development
.env.example                # Environment template
```
