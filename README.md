# ilits API

Backend service for managing a secure library catalog. Built with Go, Gin, and GORM, backed by PostgreSQL. Implements a hardened, DRY, and clean architecture with UUID-based identifiers for every book.

## Features

- RESTful CRUD endpoints for managing books (`/api/books`).
- Server-generated UUIDs for book identifiers to prevent predictable IDs.
- Layered architecture separating transport, service, and repository responsibilities.
- Centralized validation and error handling with consistent JSON envelopes.
- Middleware stack for security headers, request correlation IDs, rate limiting, gzip compression, and CORS.
- Configurable via environment variables with sane defaults (`.env.example`).
- Graceful shutdown and connection pooling tuned for production usage.
- Optional read-replica connection for isolating read traffic.
- Dedicated seeding command to load baseline catalog data.

## Getting Started

### Prerequisites

- Go 1.21+
- PostgreSQL 13+

### Setup

1. Copy `.env.example` to `.env` and adjust values if needed.
   ```bash
   cp .env.example .env
   ```
2. Export the environment variables (or use a tool like [direnv](https:
   ```bash
   set -a
   source .env
   set +a
   ```
3. Ensure the PostgreSQL database specified in `.env` exists:
   ```bash
   createdb ilits
   ```
   Configure the optional secondary database by setting the `SECONDARY_DB_*` variables if you operate a read replica.
4. Install dependencies and tidy the module:
   ```bash
   go mod tidy
   ```

### Run the API

```bash
make run
```

The server listens on `SERVER_HOST:SERVER_PORT` (default `0.0.0.0:8080`).

### Run Tests

```bash
make test
```

### Seed Database

Populate the database with a set of curated Indonesian literature titles:

```bash
make seed
```

To wipe existing book data before seeding, pass the `-reset` flag:

```bash
go run ./cmd/seed -reset
```

Integration tests leverage [httpexpect](https:

## API Overview

| Method | Endpoint           | Description                 |
|--------|--------------------|-----------------------------|
| POST   | `/api/books`       | Create a new book           |
| GET    | `/api/books`       | List books with search      |
| GET    | `/api/books/:id`   | Retrieve a book by ID       |
| PUT    | `/api/books/:id`   | Update a book               |
| DELETE | `/api/books/:id`   | Delete a book               |

All responses use a standard envelope:

```json
{
  "success": true,
  "data": {},
  "meta": {}
}
```

Validation and error responses conform to the same shape with `success: false` and meaningful messages.

## Project Structure

```
cmd/api           # Application entrypoint
cmd/seed          # CLI utility for running database seeds
internal/
  book/           # Domain model, service, repository, HTTP handler
  config/         # Environment configuration loader
  database/       # Postgres connection & migrations
  http/           # Router & middleware
   seed/           # Seed routines and default fixtures
  common/         # Shared utilities (errors, responses)
pkg/
  clock/          # Clock abstraction for deterministic tests
  server/         # Thin HTTP server wrapper
```

## Deployment Notes

- Enable `SECURE_ENFORCE_HTTPS=true` in production to force HTTPS redirects.
- Tune `RATE_LIMIT_RPS` and `RATE_LIMIT_BURST` to match expected traffic.
- Configure `TRUSTED_PROXIES` when running behind a load balancer or reverse proxy so client IP detection remains accurate.
- GORM runs auto-migrations at startup; disable or replace with managed migrations if you need stricter control.

## Next Steps

- Add authentication/authorization if multi-tenant access is required.
- Introduce observability (metrics/tracing) for deeper production insights.
- Extend the domain with borrowing/returning flows once book CRUD is validated.
