# go-shorter

A scalable URL shortener featuring short-link generation, redirection, analytics, caching, rate limiting, background processing and observability.

## Tech Stack

- Go
- PostgreSQL
- Goose
- Docker
- etc...

## Project Structure

- `cmd/api` - API application entry point
- `internal/config` - application configuration
- `internal/domain` - link entity, lifecycle rules, and Base58 short-code generation
- `internal/http` - HTTP routing and API components
- `sql/migrations` - database schema migrations
- `sql/queries` - handwritten queries for sqlc
- `deployments` - deployment and container configuration

## Status

Implemented: configuration, HTTP server lifecycle, health checking, the link domain model, the PostgreSQL `links` schema, and Base58 short-code generation. The link-creation and redirect API endpoints are next.

The deployment roadmap starts with one modular monolith on a VPS, then scales it horizontally and benchmarks the replicated deployment. Incremental decomposition follows, with analytics as the first microservice candidate. [Project plan](docs/PROJECT_PLAN.md) · [Deployment guide](docs/DEPLOYMENT.md)

## Setup

### Prerequisites

- Docker, Docker Compose

### Steps

1. copy `.env.example` to `.env`, change `POSTGRES_PASSWORD` to the password of your choice.

### PostgreSQL integration tests

Start Docker and make sure the Goose CLI is on your `PATH`. From the repository root, run:

```sh
go test -tags=integration ./internal/repository/postgres -count=1 -v
```

Testcontainers starts PostgreSQL on a mapped port, applies the migrations in `sql/migrations` through Goose, and removes the container when the test ends. Use `go test ./...` for the unit test suite.
