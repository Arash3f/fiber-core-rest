# Fiber Core REST

نسخهٔ Go از استارتر REST در `nestJs-core-rest`. قرارداد HTTP، کدهای خطا، و مرز ماژول‌ها همان‌ها هستند؛ پیاده‌سازی به سبک Go است: struct، interface، و wiring دستی به‌جای decorator و DI کانتینر Nest.

[![Go](https://img.shields.io/badge/Go-1.25-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![Fiber](https://img.shields.io/badge/Fiber-2-00ACD7?logo=go&logoColor=white)](https://gofiber.io/)
[![PostgreSQL](https://img.shields.io/badge/PostgreSQL-16-4169E1?logo=postgresql&logoColor=white)](https://www.postgresql.org/)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

## What it matches

- Access and refresh JWTs share one secret and are separated by a `type` claim (`access` / `refresh`).
- Refresh-token rotation. Only the Argon2id hash is stored.
- Public member registration. Admin and logged-in checks re-read `active` and `role` from the database.
- One error JSON: `path`, `statusCode`, `module`, `code`, `message`, `persianTranslation`, `timestamp`. Domain codes match the Nest modules (`AuthModule` 1–7, `UserModule` 1–3, `AppModule` 1).
- Unknown JSON fields are rejected. Passwords on register and change are 8–128 characters.
- User list: case-insensitive contains, bounded `take`/`skip`, sortable scalar columns, default order `createdDate` then `id`.
- Soft delete clears the refresh hash. Helmet-style headers, NUL-byte rejection, 10 MB body limit, auth throttling.
- Daily logs in `logs/`, with a separate unnatural-errors file. Secrets in bodies are redacted.
- Boot seed, fail-fast env validation, Docker Compose, graceful shutdown.

The Node event-loop watchdog is not ported. Go serves each request on its own goroutine, so that failure mode does not exist here. Request logging and shutdown cover the operational side.

## Technology

| Area | Choice |
| --- | --- |
| HTTP | Fiber 2 |
| Database | PostgreSQL via pgx |
| Passwords | Argon2id |
| Tokens | HMAC-SHA256 JWT |
| Config | Process env, validated at startup |

## Layout

```text
cmd/api/main.go          Process entry: env, pool, migrate, seed, listen, shutdown
internal/app/            Fiber setup, middleware order, OpenAPI
internal/auth/           Login, register, refresh, passwords, guards
internal/user/           Profile and admin user management, Store port, pgx adapter
internal/health/         Database readiness
internal/seed/           Optional boot accounts
internal/config/         Typed environment
internal/db/             Pool, embedded SQL migrations
internal/hash/           Argon2id
internal/token/          Access / refresh JWT
internal/httpx/          JSON decode and the shared error response
internal/errx/       Domain errors and their (module, code) pairs
internal/logx/           Daily files and redaction
```

A request moves through security headers, the NUL check, and an optional access-token parse. Route guards then decide logged-in or admin. Handlers stay thin. Services own the rules. `user.Store` is the database boundary.

## API

Outside production, Swagger UI is at `/api_docs` and the OpenAPI document is at `/docs`. Both paths come from the environment. Production does not serve them.

OpenAPI is generated from swag comments on handlers. After changing a contract, update the annotations and regenerate:

```bash
make swagger
```

Commit the generated files under `docs/` with the code change.

| Method | Path | Access | Purpose |
| --- | --- | --- | --- |
| `GET` | `/health` | Public | Process and database readiness |
| `POST` | `/auth/logIn` | Public, throttled | Access and refresh token pair |
| `POST` | `/auth/register` | Public, throttled | Register a member and sign in |
| `POST` | `/auth/refreshToken` | Public, throttled | Rotate a valid refresh token |
| `POST` | `/auth/logout` | Logged in | Revoke the stored refresh token |
| `PATCH` | `/auth/changePassword` | Admin | Replace a user's password and revoke refresh |
| `PATCH` | `/auth/changeMyPassword` | Logged in | Replace the caller's password after checking the current one |
| `GET` | `/user/me` | Logged in | Current profile |
| `POST` | `/user/updateMe` | Logged in | Change own name or username |
| `GET` | `/user` | Admin | Filter, sort, and paginate users |
| `POST` | `/user/createUser` | Admin | Create a member or admin |
| `POST` | `/user/updateUser` | Admin | Change profile, role, or active state |
| `DELETE` | `/user/:id` | Admin | Soft-delete and revoke refresh |

`POST` routes return `201`, matching Nest's default. `PATCH`, `GET`, and `DELETE` return `200`.

`GET /user` query parameters:

| Parameter | Behavior |
| --- | --- |
| `id` | UUID, exact |
| `username`, `name` | Case-insensitive contains |
| `role` | `Admin` or `Member` |
| `active` | `true`, `false`, `1`, or `0` |
| `take` | 0 through 200, default 10 |
| `skip` | Minimum 0, default 0 |
| `sortField` | A scalar user column |
| `sortDescending` | Default `true` when a field is set |

Domain error example:

```json
{
  "path": "/auth/logIn",
  "statusCode": 400,
  "module": "AuthModule",
  "code": 4,
  "message": "The username or password is incorrect",
  "persianTranslation": "نام کاربری یا پسورد اشتباه است",
  "timestamp": "2026-01-01T00:00:00.000Z"
}
```

In production, `developerMessage` and `debugError` are removed, and unexpected failures return `Internal server error`. The log line still has the real error and a redacted body.

## Getting started

Go 1.25+ and PostgreSQL 16, unless you use Docker.

```bash
cd fiber-core-rest
copy .env.sample .env.dev
go run ./cmd/api
```

Set `JWT_SECRET` to at least 16 characters. The sample admin and member passwords are for local boot only.

Default local URLs when using `.env.sample`:

- API: `http://localhost:3010`
- Swagger UI: `http://localhost:3010/api_docs`
- OpenAPI JSON: `http://localhost:3010/docs`
- Health: `http://localhost:3010/health`

Ports `3010` and `5436` stay off the Nest starter's `3000` / `5435`.

### Docker

```bash
copy docker\develop\.env.docker.dev.sample docker\develop\.env.docker.dev
docker compose -f docker/develop/docker-compose.yml up -d --build
```

Inside Compose the database host is `postgres`. The API is on `http://localhost:3010`.

```bash
docker compose -f docker/develop/docker-compose.yml down
```

Production uses the same image with `NODE_ENV=production` (no Swagger) and keeps logs in the `app_logs` volume:

```powershell
Copy-Item docker/production/.env.docker.prod.sample docker/production/.env.docker.prod
```

Set `DATABASE_PASSWORD` and `JWT_SECRET` to separately generated secrets and set `CORS_ORIGINS` to the production frontend origin. The API builds its connection URL from the database settings when `DATABASE_CONNECTION_URL` is empty.

```powershell
docker compose --env-file docker/production/.env.docker.prod -f docker/production/docker-compose.yml up -d --build --wait
```

That stack listens on host port `3011`. For an existing PostgreSQL volume, update the database role's password to match the new configuration before restarting the API. PostgreSQL uses these environment variables to initialize a fresh volume.

## Environment

The process exits before listen when a required variable is missing or has the wrong type. Templates: `.env.sample`, `docker/develop/.env.docker.dev.sample`, `docker/production/.env.docker.prod.sample`.

| Group | Variables |
| --- | --- |
| Runtime | `NODE_ENV` (`development`, `production`, `test`), `SERVER_ADDRESS`, `SERVER_PORT` |
| Docs | `SWAGGER_DOCS_PATH`, `SWAGGER_PATH`, `SWAGGER_TITLE`, `SWAGGER_DESCRIPTION` |
| Browser | `CORS_ORIGINS` (`*` or a comma-separated list) |
| Throttle | `THROTTLE_TTL_MS`, `THROTTLE_LIMIT` |
| JWT | `JWT_SECRET`, `JWT_ACCESS_EXPIRE`, `JWT_REFRESH_EXPIRE` (seconds) |
| Database | `DATABASE_CONNECTION_URL`, `DATABASE_NAME`, `DATABASE_USERNAME`, `DATABASE_PASSWORD`, `DATABASE_PORT`, `DATABASE_HOST`, `DATABASE_POOL_MAX` |
| Seed | `SEED_ON_BOOT`, `SUPER_USER_*`, `MEMBER_USER_*` |
| Argon2id | `PASSWORD_HASH_MEMORY_COST` (KiB), `PASSWORD_HASH_TIME_COST`, `PASSWORD_HASH_PARALLELISM` |

`ENV_FILE` overrides the default `.env.dev` lookup. Variables already set in the process are left alone.

## Commands

| Command | Purpose |
| --- | --- |
| `go run ./cmd/api` | Start the API. Loads `.env.dev` when that file exists |
| `make test` | Unit tests (Memory store; no Postgres) |
| `make test-integration` | Postgres store tests (`-tags=integration`) |
| `make test-e2e` | In-process Fiber + Postgres journeys (`-tags=e2e`) |
| `make test-smoke` | Live HTTP against a running API (`-tags=smoke`), fails if an explicit `BASE_URL` is unreachable |
| `make test-all` | Unit + integration + e2e (not smoke) |
| `gofmt -w .` | Format |

Tests live under `tests/`, grouped by domain (`app`, `auth`, `config`, …), with shared helpers in `tests/testutil`. They exercise exported APIs only. Migrations in `internal/db/migrations` run on startup under a Postgres advisory lock.

### Test pyramid

| Layer | Command | Needs |
| --- | --- | --- |
| Unit | `make test` | Nothing — uses `user.Memory` |
| Integration | `make test-integration` | Dedicated Postgres test database + `TEST_DATABASE_URL` |
| E2E | `make test-e2e` | Same as integration (Fiber in-process) |
| Smoke | `make test-smoke` | Running API (Compose or local); optional `BASE_URL` |

Create a separate test database. You can use the development PostgreSQL server on host port `5436` to host it:

```bash
docker compose -f docker/develop/docker-compose.yml up -d postgres
docker compose -f docker/develop/docker-compose.yml exec postgres createdb -U fiber fiber_test
```

Then set the test URL (PowerShell):

```powershell
$env:TEST_DATABASE_URL = "postgres://fiber:fiber@localhost:5436/fiber_test?sslmode=disable"
make test-integration
make test-e2e
```

Smoke against Compose API (default `http://127.0.0.1:3010`):

```bash
docker compose -f docker/develop/docker-compose.yml up -d --build
make test-smoke
```

Each database-backed test creates and removes its own schema. The test role needs permission to create schemas in the test database. Integration and E2E tests skip when `TEST_DATABASE_URL` is unset. Smoke tests skip an unreachable default endpoint and fail on an unreachable explicit `BASE_URL`.

GitHub Actions runs build, vet, unit tests, PostgreSQL integration and E2E tests, lint on changed lines, and a smoke test against the production Compose stack on pull requests and pushes to `main`.

## Commit messages

Use Conventional Commits, for example `fix(auth): reject expired refresh tokens`.
With [uv](https://docs.astral.sh/uv/getting-started/installation/) installed, set up the tools and the hook from the repository root:

```powershell
uv tool install commitizen==4.16.5
uv tool install lefthook==2.3.3
lefthook install
```

If either command is missing from your PATH after installation, run `uv tool update-shell` and reopen the terminal.
Stage your changes and run `cz commit` for interactive prompts. Lefthook validates the message for both `cz commit` and `git commit`.
GitHub Actions also checks the commit messages in pull requests and pushes to `main`.

## Authentication

1. Login or registration returns an access token and a longer-lived refresh token.
2. Both carry `id`, `username`, and `type`. The secret must be at least 16 characters.
3. The global middleware accepts only a bearer **access** token. A refresh token does not authenticate a route.
4. Logged-in and admin checks read the current row, so a soft-deleted user loses access before the access token expires.
5. Refresh checks the JWT, the `refresh` type, the active user, and the stored Argon2id hash, then rotates the pair.
6. Logout, either password change, and soft delete clear that hash.

One refresh hash is stored per user. A later login replaces the previous refresh session. Access tokens stay valid until they expire unless the account is deactivated.

## License

[MIT](LICENSE).
