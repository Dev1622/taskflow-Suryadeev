# TaskFlow Backend

## 1. Overview

TaskFlow is a minimal task management backend built for the backend engineer take-home assignment. It supports user registration and login, JWT-protected project and task management, PostgreSQL persistence, raw SQL migrations, automatic database seeding, and a Docker-based local workflow.

### Tech stack

- Go 1.23
- Chi router
- PostgreSQL 16
- PGX connection pool / driver
- golang-migrate for migrations
- JWT + bcrypt for authentication
- slog for structured logging
- Docker Compose for local orchestration

## 2. Architecture Decisions

The code is organized as a small layered service under `/backend`:

- `cmd/api`: application entrypoint
- `internal/http`: handlers, middleware, response helpers
- `internal/service`: validation, authorization, business rules
- `internal/repository`: raw SQL queries, migrations, seeding, database wiring
- `internal/models`: request/response/domain models
- `migrations`: schema and index migrations
- `tests/integration`: API integration tests

### Why this structure

- It keeps HTTP concerns separate from SQL concerns, which makes the handlers easier to read and the queries easier to test.
- It avoids ORM behavior and keeps schema ownership inside explicit SQL migrations, which the assignment explicitly asks for.
- It keeps authorization decisions in the service layer so the rules are reviewable in one place.
- Migrations and seeding run automatically when the API container starts, which makes `docker compose up` deterministic.

### Tradeoffs and intentional omissions

- I prioritized the required API, clean error handling, Docker startup, and integration tests over additional bonus endpoints.
- Pagination and `GET /projects/:id/stats` are not implemented yet.
- There is no refresh-token flow; the assignment only requires a 24-hour access token.
- The backend-only submission includes a Postman collection instead of a frontend.

## 3. Running Locally

Assumptions: Docker Desktop / Docker Engine is installed and running.

```bash
git clone https://github.com/your-name/taskflow-your-name.git
cd taskflow-your-name
cp .env.example .env
docker compose up --build
```

API available at `http://localhost:8080`

Health check:

```bash
curl http://localhost:8080/health
```

## 4. Running Migrations

Migrations run automatically during API startup before the server begins accepting requests.

If you want to rerun from a clean database locally:

```bash
docker compose down -v
cp .env.example .env
docker compose up --build
```

## 5. Test Credentials

Seed user credentials:

- Email: `test@example.com`
- Password: `password123`

The startup seed also creates:

- 1 project owned by the seed user
- 3 tasks with statuses `todo`, `in_progress`, and `done`

## 6. API Reference

### Auth

- `POST /auth/register`
- `POST /auth/login`

### Projects

- `GET /projects`
- `POST /projects`
- `GET /projects/:id`
- `PATCH /projects/:id`
- `DELETE /projects/:id`

### Tasks

- `GET /projects/:id/tasks?status=&assignee=`
- `POST /projects/:id/tasks`
- `PATCH /tasks/:id`
- `DELETE /tasks/:id`

### Example validation error

```json
{
  "error": "validation failed",
  "fields": {
    "email": "is required"
  }
}
```

### Example unauthenticated error

```json
{
  "error": "unauthorized"
}
```

### Example forbidden error

```json
{
  "error": "forbidden"
}
```

### Example not found error

```json
{
  "error": "not found"
}
```

A ready-to-import Postman collection is included at [postman/TaskFlow.postman_collection.json](postman/TaskFlow.postman_collection.json).

## 7. Running Tests

Integration tests are in [backend/tests/integration/api_integration_test.go](backend/tests/integration/api_integration_test.go). They expect a reachable PostgreSQL database through `DATABASE_URL_TEST` or `DATABASE_URL`.

Example once the Docker database is running:

```bash
docker compose up -d db
cd backend
export DATABASE_URL_TEST="postgres://taskflow:taskflow@localhost:5432/taskflow?sslmode=disable"
go test ./tests/integration -v
```

Covered scenarios:

- register success
- seeded user login success
- login failure on wrong password
- assigned user can see a project but still cannot delete a task they did not create

## 8. What I'd Do With More Time

- Add pagination to `GET /projects`
- Add `GET /projects/:id/stats`
- Add stricter UUID validation before repository calls
- Expand integration coverage for update flows, validation failures, and unauthorized access cases
- Add CI to run tests and linting on every push
- Improve request logging so authenticated user metadata is captured consistently in every log line
