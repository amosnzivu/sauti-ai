# Codex Prompt 01: Bootstrap Go Backend

## Goal

Read `AGENTS.md` and create the initial Go backend for sauti AI.

## Context

Use:
- `AGENTS.md`
- `docs/01-product-brief.md`
- `docs/02-architecture.md`
- `docs/03-data-model.md`
- `docs/04-api-contracts.md`

## Implement

1. Go module setup.
2. Chi HTTP server.
3. `/health` endpoint.
4. Config loader from environment variables.
5. Shared `IncomingMessage` model.
6. Standard JSON response helpers.
7. PostgreSQL connection setup.
8. Migrations for core MVP tables.
9. Basic repositories for conversations and reports.
10. Mock AI classifier.
11. Report creation service.
12. Tests for health endpoint and report creation.

## Constraints

- Keep handlers thin.
- Do not commit secrets.
- Use parameterized SQL.
- Keep architecture modular.

## Done when

- `go test ./...` passes.
- `go vet ./...` passes.
- `docker compose up` starts Postgres and Redis.
- `go run ./cmd/api` starts the API.
- `GET /health` returns `{ "status": "ok" }`.
