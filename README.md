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
- `migrations` - database schema migrations
- `deployments` - deployment and container configuration

## Status

Implemented: configuration, HTTP server lifecycle, health checking, the link domain model, the PostgreSQL `links` schema, and Base58 short-code generation. The link-creation and redirect API endpoints are next.

The deployment roadmap starts with one modular monolith on a VPS, then scales it horizontally and benchmarks the replicated deployment. Incremental decomposition follows, with analytics as the first microservice candidate. [Project plan](docs/PROJECT_PLAN.md) · [Deployment guide](docs/DEPLOYMENT.md)

## Setup

### Prerequisites

- Docker, Docker Compose

### Steps

1. copy `.env.example` to `.env`, change `POSTGRES_PASSWORD` to the password of your choice.
