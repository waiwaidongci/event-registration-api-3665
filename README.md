# Event Registration API

Small event registration API built with Go, Gin, and PostgreSQL.

## Requirements

- Go 1.26+
- PostgreSQL running at `127.0.0.1:55432`
- Database `event_registration`, user `postgres`, password `postgres`

## Configuration

The following environment variables are supported:

| Variable | Default |
| --- | --- |
| `HTTP_PORT` | `18103` |
| `DATABASE_URL` | `postgres://postgres:postgres@127.0.0.1:55432/event_registration?sslmode=disable` |
| `JWT_SECRET` | `event-registration-dev-secret` |
| `TOKEN_TTL` | `24h` |

## Run Migrations

Run from the project root:

```bash
go run ./cmd/migrate
```

The migration creates the schema and seeds two users:

- Admin: `admin` / `admin123`
- User: `user` / `user123`

## Start API

```bash
go run ./cmd/api
```

The API listens on `http://127.0.0.1:18103`.

## Tests

```bash
go test ./...
```

## API Overview

### Public

- `GET /healthz`
- `POST /api/v1/auth/register`
- `POST /api/v1/auth/login`

### Authenticated users

- `GET /api/v1/events`
- `GET /api/v1/events/:id`
- `POST /api/v1/events/:id/registrations`
- `GET /api/v1/registrations`
- `DELETE /api/v1/registrations/:id`

### Admin only

- `POST /api/v1/admin/events`
- `GET /api/v1/admin/events`
- `GET /api/v1/admin/events/:id/registrations`
- `GET /api/v1/admin/events/:id/registrations/export`
- `DELETE /api/v1/admin/registrations/:id`

Authenticated endpoints require an `Authorization: Bearer <token>` header.

## Example Flow

```bash
TOKEN=$(curl -sS -X POST http://127.0.0.1:18103/api/v1/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"username":"admin","password":"admin123"}' | jq -r .token)

curl -sS -X POST http://127.0.0.1:18103/api/v1/admin/events \
  -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{
    "title": "Go Meetup",
    "description": "PostgreSQL and Gin",
    "location": "Shanghai",
    "start_time": "2026-09-01T10:00:00+08:00",
    "capacity": 50,
    "deadline": "2026-08-30T10:00:00+08:00",
    "questions": [
      {"key": "company", "label": "Company", "type": "text", "required": true}
    ]
  }'
```

## Project Layout

```text
cmd/api/main.go
cmd/migrate/main.go
internal/config
internal/model
internal/repository
internal/service
internal/handler
internal/middleware
internal/router
internal/pkg
migrations
```
