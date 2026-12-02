# go-shorter — Project Master Plan & Handoff Document

This document consolidates our decisions about your Go URL shortener project, including its architecture, engineering principles, implementation roadmap, development workflow, deployment strategy, and current progress.

It is written as a handoff document for another AI coding agent. The goal is to give that agent enough context to continue development without redesigning the project, repeating completed work, or making assumptions that conflict with our decisions.

**Project identity**

- **Repository:** [github.com/gitgotgon/go-shorter](https://github.com/gitgotgon/go-shorter)
- **Language:** Go
- **Architecture:** Production-oriented modular monolith
- **Database:** PostgreSQL
- **Cache:** Redis
- **Deployment:** Docker Compose + Caddy
- **Observability:** Prometheus + Grafana
- **Development approach:** Incremental, issue-driven, production-minded engineering
- **Primary objective:** Build a resume-worthy backend project demonstrating practical Go backend engineering skills.

## 1. Project goals

The project is not intended to be just a basic URL shortener or a tutorial exercise.

We want to build something resembling a small production backend service, using realistic engineering practices.

The main learning objectives are:

1. Go backend development and idiomatic Go.
2. HTTP API design and middleware.
3. PostgreSQL schema design, migrations, and query optimization.
4. Redis caching and rate limiting.
5. Clean architecture and separation of concerns.
6. Docker-based development and deployment.
7. Reverse proxies and HTTPS.
8. Logging, metrics, monitoring, and operational visibility.
9. Concurrency and background processing.
10. Testing, CI/CD, security, and reliability.

**Important architectural decision:** We chose a modular monolith, not microservices. The project should demonstrate good boundaries and maintainability without introducing unnecessary distributed-system complexity.

## 2. Current repository state and progress

The GitHub repository is the implementation source of truth:

[go-shorter repository](https://github.com/gitgotgon/go-shorter) · [GitHub Issues](https://github.com/gitgotgon/go-shorter/issues) · [GitHub Projects](https://github.com/gitgotgon/go-shorter/projects)

The repository currently has this structure:

```
go-shorter/
├── cmd/
│   └── api/
│       └── main.go
├── internal/
│   ├── config/
│   └── http/
├── migrations/
├── deployments/
├── .env.example
├── .gitignore
├── compose.yaml
├── go.mod
└── README.md
```

The repository describes the intended product as a scalable URL shortener with short-link generation, redirects, analytics, caching, rate limiting, background processing, and observability.

### 2.1 Completed foundation work

The foundation phase is substantially complete. The following capabilities have been implemented or established across the foundation issues:

| Area                               | Progress                                                                  |
| ---------------------------------- | ------------------------------------------------------------------------- |
| Go module and project structure    | Established                                                               |
| Application configuration          | Implemented                                                               |
| Environment-based configuration    | Implemented                                                               |
| HTTP server setup                  | Implemented                                                               |
| HTTP routing                       | Implemented                                                               |
| Health-check endpoint              | Implemented; method restrictions and response contract should be verified |
| Structured logging                 | Standard library `log/slog`                                               |
| Graceful shutdown                  | Implemented                                                               |
| OS signal handling                 | Implemented                                                               |
| HTTP server timeouts               | Implemented                                                               |
| PostgreSQL Docker Compose setup    | Established                                                               |
| Persistent database volume         | Configured                                                                |
| Goose migrations                   | Established                                                               |
| Environment example and Git ignore | Established                                                               |

**Most recent foundation checkpoint:** `FOUNDATION-06`.

On December 1, you confirmed that FOUNDATION-06 had been committed and wanted to proceed to the next issue.

The work included:

- Standard-library structured logging.
- Signal-based graceful shutdown.
- A buffered server-error channel.
- Wrapped error propagation.
- HTTP server timeouts.
- Startup and shutdown lifecycle management.

There were also review points around startup log wording, shutdown close-error handling, and a typo. The next agent should inspect the current implementation before deciding whether any remain unresolved.

### 2.2 Current GitHub issue status

The public repository currently exposes seven open issues:

| Issue | Title                                    | Status |
| ----- | ---------------------------------------- | ------ |
| #1    | 01 - Define link domain model            | Open   |
| #2    | Implement database schema and migrations | Open   |
| #3    | Implement short-code generation          | Open   |
| #4    | Create short-link API                    | Open   |
| #5    | Implement redirect endpoint              | Open   |
| #6    | CRUD and link lifecycle                  | Open   |
| #7    | Error handling and middleware            | Open   |

These are the current Core URL Shortening issues, not a reason to redo the completed foundation work.

**Important distinction:** FOUNDATION-06 is the last confirmed completed development checkpoint, while CORE-01 / GitHub issue #1 is the next planned implementation task. The GitHub issue list and implementation status should be checked independently; an issue being open does not necessarily mean no related code exists.

## 3. Architecture design

### 3.1 High-level architecture

The intended production architecture is:

**Clients**

Browser, mobile apps, API consumers

**Caddy reverse proxy**

TLS termination · HTTPS · reverse proxy

**Go API — modular monolith**

HTTP handlers

Middleware

Application services

Domain model

Repository and cache adapters

**PostgreSQL**

Source of truth

**Redis**

Cache · rate limiting

**Background worker**

Analytics processing · asynchronous jobs

**Prometheus + Grafana**

Metrics · monitoring · dashboards

Target architecture, not a claim that every component has already been implemented.

### 3.2 Architectural principles

**Modular monolith**

- One Go application initially.
- One deployment unit for the API.
- Separate background worker process when needed.
- Modules organized around responsibilities.
- Avoid microservices until there is a concrete reason.

**Hexagonal architecture / ports and adapters**

We agreed to use the principles of hexagonal architecture without implementing every possible abstraction.

The dependency direction should be inward:

```
HTTP Handler
     |
     v
Application Service
     |
     v
Domain Model

Application Service
     |
     +---- Repository Interface
     |          |
     |          v
     |     PostgreSQL Adapter
     |
     +---- Cache Interface
                |
                v
           Redis Adapter
```

Rules:

- Domain logic must not depend on HTTP.
- Domain logic must not depend on PostgreSQL.
- Application services coordinate business operations.
- Infrastructure implements interfaces required by the application.
- Database-specific code stays outside the domain.
- Avoid unnecessary interfaces that have only one consumer and no meaningful boundary.

### 3.3 Proposed package organization

This is the intended direction as the project grows, not a requirement to create every directory immediately.

```
go-shorter/
├── cmd/
│   ├── api/
│   │   └── main.go
│   └── worker/
│       └── main.go
│
├── internal/
│   ├── config/
│   │
│   ├── domain/
│   │   └── link/
│   │
│   ├── service/
│   │   └── link/
│   │
│   ├── http/
│   │   ├── handler/
│   │   ├── middleware/
│   │   └── router.go
│   │
│   ├── repository/
│   │   └── postgres/
│   │
│   ├── cache/
│   │   └── redis/
│   │
│   └── worker/
│
├── migrations/
│
├── deployments/
│   ├── Dockerfile
│   ├── compose.yaml
│   └── Caddyfile
│
├── .env.example
├── .gitignore
├── compose.yaml
├── go.mod
└── README.md
```

The guiding principle is to introduce packages when actual responsibilities emerge, rather than building an elaborate empty structure in advance.

### 3.4 Technology decisions

| Component        | Decision                    | Purpose                                 |
| ---------------- | --------------------------- | --------------------------------------- |
| Language         | Go                          | Backend implementation                  |
| HTTP             | Standard library `net/http` | API and routing                         |
| Database         | PostgreSQL                  | Persistent source of truth              |
| Migrations       | Goose                       | Version-controlled schema changes       |
| Cache            | Redis                       | Read caching and rate limiting          |
| Containerization | Docker                      | Reproducible environments               |
| Orchestration    | Docker Compose              | Local and initial production deployment |
| Reverse proxy    | Caddy                       | HTTPS and traffic routing               |
| Logging          | `log/slog`                  | Structured logging                      |
| Metrics          | Prometheus                  | Application metrics                     |
| Dashboards       | Grafana                     | Operational visibility                  |

We have not committed to a specific ORM or database query-generation tool. Avoid introducing one without evaluating whether it actually helps.

We also explicitly decided not to make AWS a requirement. You do not have AWS infrastructure, and the project should remain deployable on an ordinary VPS.

## 4. Product functionality and implementation roadmap

The project should be developed in working vertical slices: implement a capability end to end, verify it, then proceed.

### Phase 0 — Foundation

Substantially completed

Purpose: establish a reliable Go application that can start, configure itself, connect to infrastructure, serve HTTP, and shut down safely.

Scope:

- Repository initialization.
- Go module and package organization.
- Configuration management.
- Environment variables.
- HTTP server.
- Routing.
- Health checks.
- Structured logging.
- Graceful shutdown.
- Signal handling.
- HTTP timeouts.
- Docker Compose PostgreSQL environment.
- Goose migration infrastructure.

Checkpoint: `FOUNDATION-06`.

The exact status of each numbered FOUNDATION issue should be reconciled with the GitHub issue history because the current public issue list only shows the seven open Core issues.

### Phase 1 — Core URL shortening

Current milestone

This is the immediate development focus.

The seven current GitHub issues are organized as follows:

**P0 — Required for core functionality**

**CORE-01 / GitHub #1 — Define link domain model**

Next planned issue

- Define the Link entity.
- ID, short code, original URL, timestamps, expiration.
- URL validation.
- Expiration semantics.
- Domain errors.
- Unit tests.
- No HTTP or database dependencies in the domain.

**CORE-02 / GitHub #2 — Database schema and migrations**

- Create the links table.
- Add constraints and indexes.
- Ensure short-code uniqueness.
- Represent expiration and active state.
- Test migration up and rollback.

**CORE-03 / GitHub #3 — Short-code generation**

- Generate URL-safe codes.
- Use cryptographically secure randomness.
- Handle collisions.
- Document or configure code length.
- Ensure concurrency cannot create duplicate active codes.

**CORE-04 / GitHub #4 — Create short-link API**

- Implement `POST /api/v1/links`.
- Validate destination URL.
- Support optional custom aliases.
- Return 409 for duplicate aliases.
- Support optional expiration.
- Document request and response formats.

**CORE-05 / GitHub #5 — Redirect endpoint**

- Implement `GET /{code}`.
- Redirect existing links.
- Return 404 for unknown codes.
- Handle expired links.
- Prevent disabled links from redirecting.
- Integration-test redirect behavior.

These acceptance criteria come directly from the current GitHub issues.

**P1 — Complete link management and request infrastructure**

**CORE-06 / GitHub #6 — CRUD and link lifecycle**

- Retrieve link metadata.
- Update link properties.
- Deactivate links.
- Respect expiration.
- Add ownership enforcement when authentication is implemented.

**CORE-07 / GitHub #7 — Error handling and middleware**

- Standardized JSON errors.
- Request IDs.
- Structured request logging.
- Panic recovery.
- Sensitive-data redaction.
- Request timeouts.

### Phase 2 — Authentication and security

Planned capabilities:

- User registration and authentication.
- Password hashing.
- Session or token-based authentication.
- Ownership of links.
- Authorization checks.
- Rate limiting.
- Input validation and abuse prevention.
- Secure HTTP headers.
- Protection against open-redirect-related abuse and malicious URLs.

The exact authentication mechanism is not yet frozen. It should be selected when we reach this phase rather than introducing it prematurely.

### Phase 3 — Redis and performance

Planned capabilities:

- Redis integration.
- Cache-aside pattern.
- Cache short-code-to-destination lookups.
- Cache invalidation on update and deletion.
- TTL-aware cache expiration.
- Rate limiting using Redis.
- Graceful handling of Redis outages.
- Benchmarking database-only versus cached redirect requests.

PostgreSQL remains the source of truth. Redis must never become the only place where important link data exists.

### Phase 4 — Analytics and background processing

Planned capabilities:

- Track redirect events.
- Collect timestamps and relevant request metadata.
- Avoid blocking redirect responses on analytics writes.
- Process events asynchronously.
- Aggregate click statistics.
- Provide link-level analytics.
- Design retention and cleanup policies.

The background worker is a separate executable but belongs to the same modular monolith project.

### Phase 5 — Operations, performance and production readiness

Planned capabilities:

- Prometheus metrics.
- Grafana dashboards.
- Request latency metrics.
- Error rates.
- Database connection metrics.
- Redis metrics.
- Structured operational logs.
- Health and readiness checks.
- Load testing.
- Benchmarking.
- Database indexes and query optimization.
- Backup and restore procedures.
- Deployment automation.
- CI/CD.
- Security hardening.

**Roadmap note:** These later phases are the agreed product direction. They are not all represented by currently opened GitHub issues. The actual GitHub backlog should be expanded incrementally as each phase approaches.

## 5. Development workflow

This is an important part of the project. We are not just writing code; we are practicing a realistic engineering workflow that can be discussed in backend interviews.

### 5.1 Issue-driven development

We agreed to use GitHub Issues as the unit of work.

Each issue should be:

- Small enough to implement and review independently.
- Focused on one capability.
- Associated with clear acceptance criteria.
- Testable.
- Explicit about dependencies.
- Ordered according to the project roadmap.

The workflow:

1. **Select the next issue**

   Consult the agreed roadmap and GitHub backlog. Do not automatically choose the numerically next issue if it conflicts with architectural dependencies.
2. **Understand the existing code**

   Inspect relevant packages, interfaces, tests, configuration, and existing conventions before proposing changes.
3. **Discuss the design**

   Explain the proposed implementation, important trade-offs, and any new dependencies before making substantial architectural changes.
4. **Implement incrementally**

   Keep changes focused on the issue. Avoid unrelated refactoring and premature abstractions.
5. **Verify**

   Run relevant unit tests, integration tests, formatting, static checks, and manual verification.
6. **Review**

   Check error handling, concurrency, security, resource lifecycle, and maintainability.
7. **Commit and update GitHub**

   Provide a clear commit message, update issue status, and document any remaining work.

### 5.2 Git workflow

The current working branch is `main`.

Our intended workflow is:

```
git status
git pull --ff-only

# Implement one issue

gofmt -w .
go test ./...

git diff
git status

git add .
git commit -m "feat(link): implement link domain model"

git push origin main
```

This is a simplified example, not a requirement to use `main` directly for every future change. Feature branches and pull requests can be introduced as the workflow becomes more sophisticated.

Important rules:

- Never overwrite uncommitted user changes.
- Never commit `.env` or credentials.
- Do not claim that a change is committed until Git confirms it.
- Keep commits focused.
- Prefer descriptive conventional-style commit messages.
- The user controls when to commit and push.

### 5.3 Testing strategy

Testing should grow alongside functionality.

| Test type         | What to verify                                             |
| ----------------- | ---------------------------------------------------------- |
| Unit tests        | Domain invariants, validation, expiration, code generation |
| Repository tests  | PostgreSQL persistence and constraints                     |
| Integration tests | HTTP handlers and PostgreSQL interactions                  |
| API tests         | Request validation, response codes, JSON schemas           |
| Concurrency tests | Code uniqueness and concurrent operations                  |
| Middleware tests  | Recovery, request IDs, error responses                     |
| Performance tests | Redirect throughput and latency                            |
| Operational tests | Shutdown, service failure and recovery                     |

Use the Go standard testing package unless another dependency provides a clear benefit.

Useful commands:

```
go test ./...
go test -race ./...
go vet ./...
gofmt -w .
```

Integration tests should use a reproducible database environment, preferably Docker Compose.

### 5.4 Engineering conventions

The agent continuing the project should follow these principles:

**Go code**

- Prefer simple, idiomatic Go.
- Use explicit error handling.
- Wrap errors with context where appropriate.
- Avoid unnecessary global state.
- Pass `context.Context` through operations that may block.
- Manage goroutines and their lifecycles explicitly.
- Avoid swallowing errors.

**Architecture**

- Keep domain logic independent of infrastructure.
- Avoid unnecessary abstractions.
- Do not expose database implementation details through HTTP handlers.
- Keep configuration explicit.
- Use dependency injection through constructors where appropriate.

**Database**

- All schema changes go through Goose migrations.
- Use parameterized SQL.
- Add indexes based on query patterns.
- Enforce critical invariants at the database level as well as in application logic.
- Test both migration and rollback behavior.

**Security**

- Never commit secrets.
- Never log passwords, authentication tokens, or sensitive request data.
- Validate externally supplied URLs.
- Treat user-provided data as untrusted.
- Use least-privilege database credentials.

## 6. Development environment and infrastructure

### 6.1 Existing environment

The recorded development setup includes:

| Component            | Recorded configuration |
| -------------------- | ---------------------- |
| Host OS              | Windows                |
| Linux environment    | WSL2                   |
| Containers           | Docker Desktop         |
| Backend              | Go                     |
| Database             | PostgreSQL             |
| Database migration   | Goose                  |
| HTTP                 | Standard library       |
| API port             | 8080                   |
| PostgreSQL host port | 127.0.0.1:5432         |
| Database name        | `go_shorter`           |
| Database user        | `go_shorter_app`       |
| Compose project      | `go-shorter`           |
| Database volume      | `postgres_data`        |

The recorded Go and PostgreSQL versions were Go 1.27.1 and PostgreSQL 19, respectively. The next agent should verify the actual installed versions rather than assume they have not changed.

### 6.2 Docker Compose

We chose Docker Compose to make development reproducible.

The intended development services are:

- PostgreSQL.
- Go API, either containerized or run directly from WSL.
- Redis when its implementation phase begins.

A typical developer workflow:

```
docker compose up -d

# Run the API
go run ./cmd/api

# Execute tests
go test ./...

# Inspect services
docker compose ps

# Inspect database logs
docker compose logs -f db
```

The exact service name should be checked against the current `compose.yaml`.

### 6.3 Database migrations

Goose is the selected migration tool.

The migration lifecycle should look like:

```
New migration
     |
     v
Write Up migration
     |
     v
Write Down migration
     |
     v
Run migration
     |
     v
Verify database schema
     |
     v
Test rollback
```

Example:

```
goose -dir migrations postgres "$DATABASE_URL" up

goose -dir migrations postgres "$DATABASE_URL" status

goose -dir migrations postgres "$DATABASE_URL" down
```

Use the appropriate connection configuration and Goose version for the actual project setup.

A previous learning topic was Goose's placeholder SQL:

```
-- +goose Up
SELECT 'up SQL query';

-- +goose Down
SELECT 'down SQL query';
```

Those are template placeholders, not actual schema migrations. They should be replaced with real migration SQL when implementing the schema.

## 7. Production deployment architecture

The agreed direction is to deploy on a conventional Linux VPS, without requiring AWS or Kubernetes.

### 7.1 Production topology

**Internet**

HTTPS traffic

**Caddy**

Ports 80 / 443 · Automatic TLS

**Private Docker network**

**Go API**

Port 8080

**Worker**

Background jobs

**PostgreSQL**

Private access

**Redis**

Private access

**Persistent storage and backups**

Database volume · Backup files · Recovery procedures

**Monitoring**

Prometheus · Grafana · Application logs

### 7.2 VPS considerations

You previously described having a Tencent Cloud VM with:

- 4 CPU cores.
- 4 GB RAM.
- 40 GB SSD.
- 3 MB network bandwidth.

This is the initial infrastructure constraint to keep in mind.

We should avoid deploying a complicated stack that consumes resources without providing meaningful learning value.

In particular:

- Start with API + PostgreSQL + Caddy.
- Introduce Redis only when implementing caching and rate limiting.
- Introduce the worker when implementing analytics.
- Monitor memory and disk consumption.
- Avoid exposing PostgreSQL and Redis publicly.

### 7.3 Deployment stages

**Stage A — Local development**

```
Windows / WSL2
    |
    +-- Go API
    |
    +-- Docker Compose
          |
          +-- PostgreSQL
```

**Stage B — First VPS deployment**

```
Internet
   |
Caddy
   |
Go API
   |
PostgreSQL
```

Use Docker Compose, persistent volumes, environment configuration, and automatic HTTPS.

**Stage C — Full application deployment**

Add:

- Redis.
- Background worker.
- Prometheus.
- Grafana.
- Operational dashboards.
- Backup automation.

### 7.4 Production deployment workflow

The intended release process is:

1. Commit and push verified application changes.
2. Run CI checks and tests.
3. Build a versioned Docker image.
4. Transfer or pull the image on the VPS.
5. Back up the database before risky schema changes.
6. Apply Goose migrations.
7. Deploy the new API and worker versions.
8. Check health endpoints and application logs.
9. Verify redirects and database connectivity.
10. Monitor metrics and retain a rollback path.

Production requirements:

- Secrets supplied through environment configuration, not source control.
- Database and Redis only reachable through private networking.
- PostgreSQL data stored in persistent volumes.
- Backups stored separately from the VPS.
- HTTPS enforced by Caddy.
- Health checks used to detect failed deployments.
- Graceful shutdown to avoid abruptly terminating requests.
- Database backup restoration tested periodically.

### 7.5 Backup strategy

The intended approach is PostgreSQL logical backups initially.

Example:

```
pg_dump -Fc "$DATABASE_URL" > backup.dump
```

Restore:

```
pg_restore \
  --clean \
  --if-exists \
  --dbname="$DATABASE_URL" \
  backup.dump
```

Backups should eventually be automated and transferred off-server. We discussed S3-compatible object storage as a future possibility, but no specific provider has been selected.

### 7.6 CI/CD

CI/CD is part of the production-readiness roadmap, not yet an implemented deployment guarantee.

The intended GitHub Actions pipeline:

```
Push / Pull Request
       |
       v
Formatting and static checks
       |
       v
Unit tests
       |
       v
Integration tests
       |
       v
Docker build
       |
       v
Publish versioned image
       |
       v
Production deployment
       |
       v
Health verification
```

We should introduce automation progressively rather than spending too much time building deployment infrastructure before the core application exists.

## 8. Important decisions and things not to change casually

| Decision                          | Reason                                                     |
| --------------------------------- | ---------------------------------------------------------- |
| Modular monolith                  | Avoid unnecessary microservice complexity                  |
| PostgreSQL as source of truth     | Reliable persistence                                       |
| Redis as a supporting component   | Performance and rate limiting, not primary storage         |
| Go standard HTTP library          | Learn Go fundamentals and keep dependencies lean           |
| Goose migrations                  | Explicit and reviewable schema changes                     |
| Caddy                             | Straightforward reverse proxy and automatic HTTPS          |
| Docker Compose                    | Sufficient for initial development and deployment          |
| Hexagonal architecture principles | Testability and clear dependency boundaries                |
| No AWS requirement                | Keep infrastructure accessible                             |
| No premature Kubernetes           | Learn containerization and operations before orchestration |
| Incremental issues                | Avoid oversized implementations and difficult reviews      |

**Avoid these architectural mistakes:**

1. Turning the application into microservices prematurely.
2. Introducing an ORM without a clear reason.
3. Making Redis a mandatory dependency for basic URL resolution.
4. Putting business logic in HTTP handlers.
5. Putting SQL queries inside domain entities.
6. Implementing analytics synchronously in the redirect request.
7. Adding complicated distributed locking where a database constraint is sufficient.
8. Creating interfaces for every struct just for the sake of abstraction.
9. Deploying a large infrastructure stack before the core feature works.

## 9. Current next task: CORE-01

The next task is **CORE-01 — Define the Link Domain Model**, corresponding to GitHub issue #1.

[Open CORE-01 on GitHub](https://github.com/gitgotgon/go-shorter/issues/1)

This is the first task in the core URL shortening milestone.

### Expected implementation

The agent should start by examining the existing code and then define the domain model.

The conceptual entity:

```
type Link struct {
    ID          ...
    ShortCode   ...
    OriginalURL ...
    CreatedAt   ...
    UpdatedAt   ...
    ExpiresAt   ...
    // Active state, if required by the domain design
}
```

This is illustrative, not a finalized implementation.

The agent needs to decide and explain:

1. What is the difference between a database ID and a short code?
2. What URL formats are accepted?
3. How should expiration be represented?
4. What happens when a link is expired?
5. What constitutes an invalid link?
6. Which errors belong to the domain?
7. Which invariants should be enforced by constructors or domain methods?

### Acceptance criteria

- Link entity has ID, short code, original URL, timestamps, and expiration.
- Invalid URLs are rejected.
- Expired links cannot redirect.
- Domain logic does not depend on HTTP or database libraries.
- Appropriate unit tests cover the domain rules.

Do not implement PostgreSQL repositories, HTTP handlers, or Redis as part of this issue unless the existing code requires a minimal supporting change.

The goal is to establish a clean domain foundation for subsequent issues.

## 10. What is deliberately not finalized yet?

The following decisions should be made when their relevant implementation phases arrive.

| Topic                                   | Status           |
| --------------------------------------- | ---------------- |
| Authentication mechanism                | Not finalized    |
| Password hashing library                | Not selected     |
| API token versus session design         | Not finalized    |
| PostgreSQL query-generation approach    | Not selected     |
| Redis cache invalidation strategy       | To be designed   |
| Analytics event delivery mechanism      | Not selected     |
| Worker job architecture                 | To be designed   |
| Metrics naming and dashboard design     | To be designed   |
| CI/CD deployment mechanism              | Planned          |
| Backup storage provider                 | Not selected     |
| Production domain and TLS configuration | To be configured |

The next agent should not interpret these as permission to introduce arbitrary dependencies immediately.

## 11. Instructions for the next AI coding agent

The following is a ready-to-copy handoff prompt.

### AI Agent Handoff — go-shorter

You are continuing an existing Go URL shortener project. Your job is to act as a senior Go backend engineer and mentor, helping develop the project incrementally.

#### Repository

[https://github.com/gitgotgon/go-shorter](https://github.com/gitgotgon/go-shorter)

Module: `github.com/gitgotgon/go-shorter`

Branch: `main`

The GitHub repository is the source of truth for implementation. The agreed project roadmap determines development order.

#### Project objective

Build a production-oriented, resume-worthy Go URL shortener demonstrating practical backend engineering skills.

The project should eventually support:

- URL shortening and redirects
- PostgreSQL persistence
- Redis caching and rate limiting
- Link lifecycle management
- Authentication and authorization
- Analytics
- Background processing
- Monitoring and observability
- Production deployment

#### Non-negotiable architecture decisions

1. Use a modular monolith, not microservices.
2. Apply hexagonal architecture / ports-and-adapters principles without overengineering.
3. PostgreSQL is the source of truth.
4. Redis is a supporting cache and rate-limiting component.
5. Use Go's standard `net/http` library.
6. Use Goose for database migrations.
7. Use Docker Compose for local development and initial deployment.
8. Use Caddy as the production reverse proxy and HTTPS provider.
9. Use `log/slog` for structured logging.
10. Plan for Prometheus and Grafana observability.
11. Do not require AWS or Kubernetes.
12. Keep domain logic independent of HTTP and database libraries.

#### Current implementation checkpoint

Foundation work has reached `FOUNDATION-06`.

The existing application has configuration management, HTTP server setup, routing, health checks, structured logging, graceful shutdown, signal handling, HTTP timeouts, and Docker Compose PostgreSQL infrastructure.

The user confirmed that FOUNDATION-06 was committed on December 1, 2026.

Inspect the actual repository before assuming every detail is complete.

#### Current GitHub backlog

The current Core URL Shortening milestone contains:

- #1 — 01 - Define link domain model (P0)
- #2 — Implement database schema and migrations (P0)
- #3 — Implement short-code generation (P0)
- #4 — Create short-link API (P0)
- #5 — Implement redirect endpoint (P0)
- #6 — CRUD and link lifecycle (P1)
- #7 — Error handling and middleware (P1)

#### Immediate next task

Start with GitHub issue #1:

[https://github.com/gitgotgon/go-shorter/issues/1](https://github.com/gitgotgon/go-shorter/issues/1)

Define the Link domain entity, validation rules, expiration semantics, domain errors, and unit tests.

Do not skip ahead to database implementation, Redis, or API handlers.

#### Future roadmap

Phase 1: Core URL shortening.

Phase 2: Authentication and security.

Phase 3: Redis caching and performance.

Phase 4: Analytics and background processing.

Phase 5: Production readiness, observability, load testing, CI/CD, backups, and optimization.

Expand the GitHub backlog incrementally as phases approach.

#### Development workflow

For every issue:

1. Inspect the current repository and Git status.
2. Read the GitHub issue and its acceptance criteria.
3. Check dependencies and existing implementation.
4. Explain the proposed design and trade-offs.
5. Implement only the relevant scope.
6. Write appropriate tests.
7. Run formatting, tests, and relevant static checks.
8. Review the changes for correctness and maintainability.
9. Summarize files changed, implementation decisions, and verification results.
10. Provide a suggested commit message.

Do not commit or push without the user's approval.

Never overwrite uncommitted user changes.

#### Mentoring requirements

The user is learning Go backend engineering and wants to understand real production engineering practices.

Do not merely generate code.

Explain:

- Why a particular design is appropriate.
- What alternatives exist.
- What trade-offs are involved.
- How production systems handle the problem.
- Which Go language features are being used.
- How the implementation can be tested.

Prefer teaching practical engineering concepts through the actual project.

Avoid:

- Overengineering.
- Premature abstractions.
- Unnecessary dependencies.
- Large unrelated refactors.
- Implementing future phases prematurely.

#### Production direction

The target deployment is a Linux VPS using Docker Compose:

Internet → Caddy → Go API → PostgreSQL.

Redis, background workers, Prometheus, and Grafana will be added incrementally.

Use persistent database storage, private networking, environment-based secrets, automated backups, HTTPS, health checks, and graceful shutdown.

AWS is not a requirement.

#### First action

Inspect the latest state of the GitHub repository, including:

- `go.mod`
- `cmd/api/main.go`
- `internal/config`
- `internal/http`
- `migrations`
- `compose.yaml`
- `.env.example`
- README

Then assess readiness for CORE-01.

Continue from the existing implementation. Do not recreate the foundation or redesign the architecture without a concrete reason.

## 12. Project status at a glance

**Development roadmap**

| Phase                                | Status               |
| ------------------------------------ | -------------------- |
| Foundation                           | Substantially complete |
| Core URL shortening                  | Current phase        |
| Authentication and security          | Planned              |
| Redis and performance                | Planned              |
| Analytics and background processing  | Planned              |
| Operations and production readiness  | Planned              |

Qualitative roadmap status, not measured implementation percentages.

**My recommendation for transferring this project:** Give the next agent both this document and access to the GitHub repository. The handoff prompt provides architectural continuity, while the actual source code and GitHub issues establish what has really been implemented.

One important rule: never let the new agent assume that a planned feature is already implemented just because it appears in this roadmap.
