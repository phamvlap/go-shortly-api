# Shortly API

A Clean Architecture URL shortening backend built with Go, Fiber v3, PostgreSQL, Redis, and Asynq.
It converts long URLs into short, shareable links with low-latency cached redirects and asynchronous click tracking & analytics.

## Table of Contents

- [Tech Stack](#tech-stack)
- [Functions](#functions)
- [Project Structure](#project-structure)
- [Getting Started](#getting-started)
- [Environment Variables](#environment-variables)
- [Next Phase (Roadmap)](#next-phase-roadmap)

## Tech Stack

- **API & Auth:** Go, Fiber v3, JWT + Refresh Tokens, Swagger (`swaggo`)
- **Database:** PostgreSQL, GORM, Atlas (migrations)
- **Cache & Queue:** Ristretto (L1) + Redis (L2), Asynq (background worker)
- **Email:** Resend

## Functions

- **Auth & Profile:** Registration, email verification (async via Resend), login, refresh token rotation, logout, and `GET /api/v1/users/me`.
- **URL Shortener:** Create, list (paginated), get details, soft-delete with cache invalidation, and `GET /:code` redirect backed by L1/L2 caching + `singleflight`.
- **Click Tracking & Analytics:** Non-blocking buffered click ingestion via Asynq worker into monthly partitioned `click_events` (with UA parsing & bot filtering), plus `GET /api/v1/urls/:id/analytics/overview`.
- **Operations:** Health checks (`/health`, `/health/live`, `/health/ready`) and Swagger UI.

## Project Structure

- `cmd/api` — HTTP API & redirect server entrypoint
- `cmd/worker` — Asynq worker entrypoint (emails, click batches, daily partition maintenance)
- `internal/` — Core application code (Clean Architecture)
  - `domain/` — Business entities, value objects, and domain errors (`auth`, `user`, `url`, `analytics`, `refreshtoken`, `verificationcode`)
  - `application/` — Use cases, port interfaces (`ports/`), and validation
  - `infrastructure/` — Adapters for PostgreSQL/GORM, Redis + Ristretto cache, Asynq queue, JWT/bcrypt auth, Resend mailer, and UA parser
  - `transport/` — HTTP handlers, Fiber router, middleware, request/response DTOs, Swagger, and Asynq worker handlers
  - `bootstrap/` — Dependency wiring and lifecycle startup for API and worker
  - `config/` — Environment loading and validation
- `pkg/` — Shared reusable utilities (`pagination`, `random`, `validate`)
- `migrations/` — Atlas SQL migrations

## Getting Started

1. Copy `.env.example` to `.env` and fill in your PostgreSQL, Redis, JWT, and Resend settings.
2. Apply SQL migrations using Atlas:
   ```bash
   atlas migrate apply --env gorm --url "<database_url>"
   ```
3. Run the API and worker (in separate terminals):
   ```bash
   make run      # or: make dev (live reload with air)
   make worker
   ```

### Useful Commands

Run `make help` to see all available targets:

- `make build` — Build API and worker binaries to `bin/`
- `make check` — Run `go vet` and unit tests (`-race`)
- `make test-cover` — Run unit tests with coverage summary
- `make test-integration` — Run integration tests
- `make swagger` — Regenerate OpenAPI/Swagger docs
- `make clean` — Remove build and coverage artifacts

## Environment Variables

See `.env.example` for a ready-to-copy template.

| Variable | Default | Description |
| --- | --- | --- |
| **App** | | |
| `APP_NAME` | `shortly-api` | Application name |
| `APP_PORT` | `8080` | HTTP server port |
| `APP_BASE_URL` | `http://localhost:<APP_PORT>` | Public base URL used to build short links |
| `APP_ENV` | `development` | Environment (`development`, `staging`, `production`) |
| `APP_SECRET_KEY` | `default_secret_key` | App secret key (min 32 bytes outside `development`) |
| **PostgreSQL** | | |
| `DB_HOST` | `localhost` | Database host |
| `DB_PORT` | `5432` | Database port |
| `DB_USERNAME` | `postgres` | Database username |
| `DB_PASSWORD` | `password` | Database password |
| `DB_NAME` | `shortly` | Database name |
| `DB_SSLMODE` | `disable` | PostgreSQL SSL mode |
| **Redis** | | |
| `REDIS_HOST` | `localhost` | Redis host (cache & Asynq queue) |
| `REDIS_PORT` | `6379` | Redis port |
| `REDIS_USERNAME` | `""` | Redis ACL username |
| `REDIS_PASSWORD` | `""` | Redis password |
| `REDIS_DB` | `0` | Redis database index |
| `REDIS_TLS_ENABLED` | `false` | Enable TLS for Redis connections |
| **Resend (Email)** | | |
| `RESEND_API_KEY` | `""` | Resend API key |
| `RESEND_FROM_EMAIL` | `""` | Verified sender email address |
| **Auth (JWT)** | | |
| `AUTH_JWT_SECRET_KEY` | `default_jwt_secret_key` | JWT signing secret (min 32 bytes outside `development`) |
| `AUTH_JWT_ISSUER` | `shortly-api` | JWT `iss` claim |
| `AUTH_JWT_AUDIENCE` | `shortly-api` | JWT `aud` claim |
| `AUTH_ACCESS_TOKEN_TTL` | `15` | Access token lifetime (minutes) |
| `AUTH_REFRESH_TOKEN_TTL` | `10080` | Refresh token lifetime (minutes, 7 days) |
| **Swagger** | | |
| `SWAGGER_ENABLED` | `!production` | Enable Swagger UI |
| `SWAGGER_PATH` | `/swagger/*` | Swagger UI route path |
| `SWAGGER_HOST` | `""` | Override OpenAPI host |
| `SWAGGER_BASE_PATH` | `/` | OpenAPI base path |
| `SWAGGER_PERSIST_AUTH` | `true` | Persist auth token in Swagger UI |
| `SWAGGER_FILTER_ENABLED` | `true` | Enable endpoint filter in Swagger UI |
| **Click Tracking** | | |
| `CLICK_TRACKING_ENABLED` | `false` | Enable async click tracking |
| `CLICK_BUFFER_SIZE` | `10000` | In-memory click buffer size |
| `CLICK_BATCH_SIZE` | `200` | Max clicks flushed per Asynq batch |
| `CLICK_FLUSH_INTERVAL` | `1s` | Buffer flush interval (Go duration) |
| `CLICK_TASK_MAX_RETRY` | `5` | Max retries for click batch tasks |
| `CLICK_TASK_TIMEOUT` | `30s` | Timeout for click batch tasks (Go duration) |
| `CLICK_VISITOR_SECRET` | `default_click_visitor_secret` | Secret for visitor hashing (min 32 bytes outside `development` when enabled) |
| **HTTP Proxy** | | |
| `HTTP_TRUST_PROXY` | `false` | Trust reverse-proxy headers for client IP |
| `HTTP_TRUSTED_PROXIES` | `""` | Comma-separated trusted proxy IPs/CIDRs |
| `HTTP_PROXY_HEADER` | `X-Forwarded-For` | Header used to read client IP when `HTTP_TRUST_PROXY=true` |

## Next Phase (Roadmap)

- **URL Management:** `PATCH /api/v1/urls/:id` (edit destination, enable/disable), custom aliases, and custom expiration (`expires_at`).
- **Admin Management:** Superuser endpoints for user management (list, suspend/activate), URL moderation/takedown, and platform-wide stats.
- **Analytics v2:** Date-range filters, time-series charts, unique visitors, and referrer/device/browser/geo breakdowns.
- **Security & Scale:** Redis-backed rate limiting (create & redirect endpoints), password reset flow, and Redis Pub/Sub for multi-node L1 cache invalidation.
- **DevOps & Observability:** Docker/Compose setup, CI workflow, and metrics/tracing (Prometheus / OpenTelemetry).
