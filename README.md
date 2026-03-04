# b_habit_api

Small REST API for tracking one person's bad habits and related spending.

## Stack
- Go 1.24+
- Gin (`github.com/gin-gonic/gin`)
- GORM (`gorm.io/gorm`)
- PostgreSQL driver (`gorm.io/driver/postgres`)

## Project structure
- `main.go`: application wiring (DB, dependency construction, route registration).
- `internal/config`: environment-based configuration loading.
- `internal/handler`: HTTP handlers (Gin context + request/response mapping).
- `internal/service`: business/use-case logic.
- `internal/repository`: data-access layer (GORM).

## Run locally
1. Ensure PostgreSQL is running.
2. Configure DB env vars:

```bash
export DB_HOST=localhost
export DB_PORT=5432
export DB_USER=andriipuziuk
export DB_PASSWORD=postgres
export DB_NAME=postgres
export DB_SSLMODE=disable
```
3. Start the API:

```bash
go run .
```

Server starts on `http://localhost:8080`.

## Test

```bash
go test ./...
```

OpenAPI spec: `openapi.yaml`

## API overview
Base URL: `http://localhost:8080`

### `GET /users`
Returns all users from DB.

Response `200`:

```json
[
  {
    "id": "...",
    "first_name": "Andrii",
    "last_name": "Puziuk",
    "email": "andrii@example.com",
    "created_at": "2026-02-17T10:00:00Z",
    "updated_at": "2026-02-17T10:00:00Z"
  }
]
```

Error `500`: DB not initialized or query failure.

### `POST /auth/register`
Registers a user with email and password.

Request body:

```json
{
  "first_name": "Andrii",
  "last_name": "Puziuk",
  "email": "andrii@example.com",
  "password": "secret123"
}
```

Response `201`:

```json
{
  "id": "...",
  "first_name": "Andrii",
  "last_name": "Puziuk",
  "email": "andrii@example.com",
  "created_at": "2026-02-17T10:00:00Z",
  "updated_at": "2026-02-17T10:00:00Z"
}
```

Errors:
- `400` invalid JSON body.
- `409` user with this email already exists.
- `500` DB not initialized or insert failure.

### `GET /habits`
Returns a placeholder in-memory list.

Response `200`:

```json
[
  {
    "ID": "1",
    "Name": "Sigarettes"
  }
]
```

### `POST /habits`
Creates a habit.

Request body:

```json
{
  "name": "Smoking",
  "category": "nicotine",
  "description": "Pack a day",
  "active": true
}
```

Note: current implementation always stores `active` as `true`.

Response `201`:

```json
{
  "id": "...",
  "name": "Smoking",
  "category": "nicotine",
  "description": "Pack a day",
  "active": true,
  "created_at": "2026-02-17T10:00:00Z",
  "updated_at": "2026-02-17T10:00:00Z"
}
```

Errors:
- `400` invalid JSON body.
- `500` DB not initialized or insert failure.

### `GET /spends`
Returns a placeholder in-memory list.

Response `200`:

```json
[
  {
    "ID": "1",
    "HabitID": "1"
  }
]
```

## Notes
- DB auto-migration runs on startup for models in `models/models.go`.
- Current `GET /habits` and `GET /spends` are static placeholders and not DB-backed.
