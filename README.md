# anemone

An exploratory Go project focused on learning the language while exploring Domain-Driven Design and clean layer separation.

## Architecture

The project follows a layered architecture to maintain clear separation of concerns:

- **Handler** — HTTP request/response handling
- **Service** — Business logic and domain rules
- **Repository** — Data persistence and access
- **Domain** — Core domain models

## Running

Requires PostgreSQL. Configure the connection string in `main.go` and run:

```bash
go run main.go
```

Server listens on `:8000`.

## Endpoints

- `GET /users/{id}` — Get user by ID
- `PATCH /users/{id}` — Update user
- `GET /debug/session` — Debug endpoint

