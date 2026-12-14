# go-shorter — Project Master Plan & Handoff Document

This document consolidates our decisions about your Go URL shortener project, including its architecture, engineering principles, implementation roadmap, development workflow, deployment strategy, and current progress.

It is written as a handoff document for another AI coding agent. The goal is to give that agent enough context to continue development without redesigning the project, repeating completed work, or making assumptions that conflict with our decisions.

**Project identity**

- **Repository:** [github.com/gitgotgon/go-shorter](https://github.com/gitgotgon/go-shorter)
- **Language:** Go
- **Architecture:** Production-oriented modular monolith
- **Database:** PostgreSQL
- **Cache:** Redis
- **Deployment:** Docker Compose + Caddy initially; target of horizontally scalable stateless replicas with shared PostgreSQL and Redis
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
11. Horizontal scalability and distributed deployment readiness: stateless application nodes, shared PostgreSQL and Redis, and selective service extraction only when a measured need justifies it.

**Important architectural decision:** We chose a modular monolith, not microservices. The project should demonstrate good boundaries and maintainability without introducing unnecessary distributed-system complexity. Microservices are not a milestone or a resume checkbox; they are an option exercised incrementally with the strangler fig pattern if a concrete trigger appears — divergent scaling profile, availability requirement, team ownership, or release cadence. A single database-backed API deployed as multiple stateless replicas behind a load balancer already provides a legitimate distributed deployment.

**Career signal:** The primary objective is a resume-worthy backend project, and interviewers reward depth over breadth. The strongest signal comes from data integrity, concurrency handling, observability, deployment discipline, load-test evidence, and clearly reasoned trade-offs — not from the number of deployable services.

### 1.1 Portfolio strategy

The project is a portfolio, not a specification to execute literally. Three rules shape the plan:

1. **Depth over breadth.** Finish and harden one vertical slice before starting the next phase. A polished create/redirect service with tests, CI, a live deployment, and documented decisions is stronger than several half-finished phases. Breadth only counts when each part is finished enough to discuss in depth.
2. **Evidence over claims.** Every quality claim should be backed by an artifact in the repository: tests running in CI, an OpenAPI contract, ADRs, benchmark and load-test numbers, deployment instructions, dashboard screenshots or trace examples, and — once deployed — a live URL.
3. **Issues are guidance, not contracts.** GitHub issues describe intended work. The plan may reorder, split, merge, or amend them when the portfolio goal or a technical constraint justifies it; record significant deviations in this document.

**What a reviewer should see quickly.** The README should make the service intelligible in a few minutes: what it does, how to run it, the API contract, an architecture diagram, the key trade-offs (linked to ADRs), measured performance, and the deployment URL.

**Non-goals.** A web UI, social login, an analytics dashboard product, multi-region replication, Kubernetes, and URL reputation scanning. They add surface without demonstrating backend depth at this stage; revisit only if one becomes a concrete interview story.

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
│   ├── domain/
│   └── http/
├── migrations/
├── docs/
├── deployments/
├── .env.example
├── .gitignore
├── compose.yaml
├── go.mod
└── README.md
```

The repository describes the intended product as a scalable URL shortener with short-link generation, redirects, analytics, caching, rate limiting, background processing, and observability.

### 2.1 Completed work

The foundation phase is complete. The following capabilities have been implemented or established across the foundation and core issues:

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
| Link domain model                  | Implemented (CORE-01)                                                     |
| Links schema and migrations        | Implemented and verified (CORE-02)                                        |
| Short-code generation              | Implemented and committed (CORE-03)                                        |

**Most recent committed checkpoint:** `CORE-03` (December 2, 2026). Short-code generation is committed; CORE-04 is next.

`FOUNDATION-06` (December 1, 2026) included:

- Standard-library structured logging.
- Signal-based graceful shutdown.
- A buffered server-error channel.
- Wrapped error propagation.
- HTTP server timeouts.
- Startup and shutdown lifecycle management.

Since the foundation checkpoint:

- **CORE-01 — link domain model** (`internal/domain/link.go`): `Link` entity with internal ID, short code, original URL, timestamps, expiration, and active state. `NewLink` validates inputs and returns sentinel errors (`ErrInvalidShortCode`, `ErrInvalidURL`, `ErrExpirationNotInFuture`); `IsExpired` and `CanRedirect` express lifecycle rules. Unit tests are deterministic and the domain depends only on the standard library.
- **CORE-02 — database schema and migrations** (`migrations/20261127062413_create_links.sql`): `links` table with a `BIGINT` identity primary key, unique `short_code VARCHAR(16)`, `original_url TEXT`, application-owned `created_at`/`updated_at` (no database defaults), nullable `expires_at`, and `active BOOLEAN`. Named constraints `links_short_code_not_blank` and `links_expires_after_created` enforce the domain invariants at the database level. Migration up/down and re-application were verified against local PostgreSQL with Goose.
- **CORE-03 — short-code generation** (`internal/domain/shortcode.go`): `GenerateShortCodeBase58` returns cryptographically random Base58 codes. The alphabet has 58 symbols (`0`, `O`, `I`, and `l` are excluded), the default length is 8 (≈46.9 bits), and rejection sampling (`b & 0x3F`, rejecting 58–63) avoids modulo bias. Tests cover length, alphabet membership, invalid lengths, the default length, and concurrent generation under `-race`. The generator calls `crypto/rand` directly, so deterministic byte-stream and reader-failure tests are not possible without an injectable reader; this is a known testability trade-off. Implementation and tests are committed.

The initial migration was consolidated in place during local development (constraints and timestamp ownership folded into the original file). This is acceptable only while no shared or deployed database has applied it. Once any environment beyond local development exists, migrations become strictly append-only.

### 2.2 Current GitHub issue status

The repository's Core URL Shortening backlog contains seven issues. Implementation and tracker status should be reconciled independently:

| Issue | Title                                    | Implementation status | Tracker status |
| ----- | ---------------------------------------- | --------------------- | -------------- |
| #1    | 01 - Define link domain model            | Implemented           | May still show open; close manually |
| #2    | Implement database schema and migrations | Implemented           | May still show open; close manually |
| #3    | Implement short-code generation          | Implemented and committed | Open; close manually |
| #4    | Create short-link API                    | Next: 04a basic create, then 04b idempotency | Open           |
| #5    | Implement redirect endpoint              | Planned               | Open           |
| #6    | CRUD and link lifecycle                  | Planned (P1)          | Open           |
| #7    | Error handling and middleware            | Planned (P1)          | Open           |

These are the current Core URL Shortening issues, not a reason to redo the completed foundation work. Idempotency is a plan amendment to CORE-04 (step 04b), not a separate GitHub issue; record the split on the issue when it is worked.

**Important distinction:** CORE-03 is the last confirmed committed checkpoint. GitHub issue #3 may still show open until it is closed manually. The GitHub issue tracker is not updated automatically when code lands, and an issue being open does not necessarily mean no related code exists.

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

**Event broker (candidate)**

Decouples the API from analytics · Redis Streams, NATS JetStream, RabbitMQ, or Kafka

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
- Keep application nodes stateless. State that must be consistent across nodes — sessions, rate-limit counters, caches, sequences — lives in PostgreSQL or Redis, never in process memory.
- Idempotency records for create requests live in PostgreSQL and commit in the same transaction as the link insert. Never keep idempotency state in process memory, and scope keys to the client identity once authentication exists.
- Enforce cluster-wide invariants with database constraints, not in-process checks. The unique short-code index is the authority under concurrency; no distributed lock is required for uniqueness.
- Run database migrations as a deployment step, never at application startup. Multiple nodes must not race to migrate.
- Design background work with atomic claiming (`SELECT ... FOR UPDATE SKIP LOCKED`) or leader election; never assume a single worker process.
- Deliver analytics events through a transactional outbox and a broker; at-least-once is the default assumption, so consumers must be idempotent and event handling must tolerate duplicates.
- Treat clock skew as expected across nodes. Application-generated timestamps are acceptable with NTP-synchronized hosts, but cross-node ordering is only approximate. One authoritative clock (PostgreSQL time returned via `RETURNING`) is the alternative if strict ordering becomes necessary.
- Expose readiness separately from liveness before multi-node rollout, and use request IDs for cross-node log correlation.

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
│   │   └── postgres/          # Handwritten adapter
│   │       ├── queries/       # Handwritten SQL
│   │       └── sqlcgen/       # Generated Go
│   │
│   ├── cache/
│   │   └── redis/
│   │
│   ├── broker/
│   │   └── redisstreams/
│   │
│   ├── analytics/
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
├── sqlc.yaml                  # Planned in CORE-04a
└── README.md
```

The guiding principle is to introduce packages when actual responsibilities emerge, rather than building an elaborate empty structure in advance.

### 3.4 Technology decisions

| Component        | Decision                    | Purpose                                 |
| ---------------- | --------------------------- | --------------------------------------- |
| Language         | Go                          | Backend implementation                  |
| HTTP             | Standard library `net/http` | API and routing                         |
| Database         | PostgreSQL                  | Persistent source of truth              |
| Database driver  | `pgx/v5` (`pgxpool`)        | Runtime PostgreSQL access and typed SQLSTATE errors for collision detection; planned for CORE-04a. |
| Typed SQL        | [`sqlc`](https://docs.sqlc.dev/) | Build-time generator for typed Go bindings over handwritten SQL; selected for CORE-04a, not yet integrated. |
| Migrations       | Goose                       | Version-controlled schema changes       |
| Idempotency      | PostgreSQL-backed key table | Atomic with link creation; no new dependency |
| Cache            | Redis                       | Read caching and rate limiting          |
| Containerization | Docker                      | Reproducible environments               |
| Orchestration    | Docker Compose              | Local and initial production deployment |
| Reverse proxy    | Caddy                       | HTTPS and traffic routing               |
| Logging          | `log/slog`                  | Structured logging                      |
| Metrics          | Prometheus                  | Application metrics                     |
| Dashboards       | Grafana                     | Operational visibility                  |

**Why `sqlc` now:** CORE-04a introduces the first PostgreSQL queries, so adopting it there avoids writing and then replacing manual parameter binding and row scanning. Handwritten `pgx` alone would have fewer moving parts for one insert, but typed bindings are more useful as CORE-04b adds transactional queries and CORE-05 adds lookups. Unlike an ORM, `sqlc` keeps SQL explicit. The trade-off is a pinned generator and a CI check to keep generated code in sync. `pgx` still owns connections and transactions; Goose still applies migrations. The handwritten adapter maps generated types and database errors at its boundary; neither leaks into the service or domain.

**Dependency policy (updated December 3, 2026).** The standard library remains the default. A dependency is justified when it solves a genuinely complex problem — a protocol implementation, typed database access, distributed caching, metrics exposition — that would otherwise take disproportionate time or carry real correctness risk. Each addition requires a short written decision: the problem, the alternatives considered, and the trade-offs accepted. Prefer narrow libraries that stay within `net/http` idioms (for example `chi` over `gin`) and keep dependencies out of the domain layer; no dependency may own business rules. Routing and middleware stay on the standard library unless composition becomes genuinely unwieldy. Saving a little time is not by itself a reason to adopt a library; avoiding a library is not by itself a virtue.

**Technology candidates (not yet adopted).** Tools worth knowing about now, to be evaluated when their problem actually appears. Being listed here is not a commitment; each adoption still needs the short written decision described above.

| Problem | Candidate | Evaluation note |
| --- | --- | --- |
| Integration-test database | `testcontainers-go` | Disposable real PostgreSQL per test run; heavier than env-guarded tests against the Compose database. |
| Short-code obfuscation / zero-collision generation | Format-preserving encryption (FF1/FF3-1) | Deferred. Requires a vetted crypto library, key management and rotation, and a sequence for the counter; custom aliases still share the namespace. Do not hand-roll. |
| Event broker / message queue | Redis Streams, NATS JetStream, RabbitMQ, Kafka | Selected in Phase 4 with an ADR. Redis Streams is the low-ops default because Redis is already in the stack; Kafka is heavier to run on a small VPS. |
| Test assertions and diffs | `go-cmp` | Readable diffs; test-only ergonomics. Adopt only when hand-written comparisons get noisy. |
| Static and vulnerability checks | `golangci-lint`, `govulncheck` | Tooling, not runtime dependencies; minimal CI starts in Phase 1, expanded in Phase 5. |
| Redis client | `redis/go-redis/v9` | Standard narrow client; planned for Phase 3. |
| Single-node rate limiting | `golang.org/x/time/rate` | Useful for a local limiter; not a substitute for distributed Redis-backed limiting. |
| Metrics exposition | `prometheus/client_golang` | Standard Prometheus client; planned for Phase 5. |
| Distributed tracing | OpenTelemetry Go | Genuinely complex; do not hand-roll. Planned for Phase 6. |
| Contract-first API tooling | OpenAPI + `oapi-codegen` | A checked-in OpenAPI spec is a Phase 1 portfolio artifact after CORE-05; code generation remains optional. |
| Load testing | `k6` or `vegeta` | Baseline run after CORE-05; rigorous methodology and published p95/p99 in Phase 5. |
| Routing/middleware fallback | `chi` | Escape hatch only if stdlib middleware composition becomes genuinely unwieldy; handlers stay `http.Handler`-compatible. |

We also explicitly decided not to make AWS a requirement. You do not have AWS infrastructure, and the project should remain deployable on an ordinary VPS.

### 3.5 Deployment and scaling posture

The intended deployment is horizontal scaling of the modular monolith, not decomposition into microservices:

```
Load balancer / reverse proxy
        |
   N stateless API replicas
        |
   PostgreSQL primary (single writer) + shared Redis + event broker (candidate)
        |
   Worker pool (when analytics and background work exist)
```

Rules:

- Multiple API replicas share one PostgreSQL primary and one Redis. All application nodes are stateless; no local disk or process memory is required for correctness.
- Short-code uniqueness, duplicate aliases, and other cluster-wide invariants are enforced by database constraints. Application-level existence checks are optimizations, not guarantees.
- Migrations run once as part of deployment, before new application replicas start. Applied migrations are append-only in shared environments.
- A worker pool claims jobs atomically. Duplicate processing must be safe (idempotent consumers) because at-least-once delivery is the default assumption.
- Readiness checks (`/readyz`) verify database and Redis connectivity so the load balancer only routes traffic to nodes that can serve it.
- Request IDs and structured logs make requests traceable across replicas.
- Distributed rate limiting uses shared state in Redis, not per-node counters.

**Microservices stance.** The project does not adopt microservices wholesale. When a component genuinely diverges — for example, analytics ingestion has a different scaling profile from redirects — it can be extracted incrementally with the strangler fig pattern: preserve the public HTTP contract, move one responsibility out, give it its own data ownership, communicate through an event stream, and document the migration. The first natural extraction candidate is the analytics pipeline. A distributed monolith (services sharing a database or communicating through synchronous call chains) is explicitly avoided.

**Extraction order and guardrails.** Analytics is first because its scaling profile and delivery semantics are naturally asynchronous. A redirect/read-path service is a later candidate only if load evidence shows it needs independent scaling, and it requires a data-distribution design (read model or replication) because redirects must not call the link-management service synchronously. Authentication is a candidate only when a product or team boundary justifies it. Every extraction needs a measured trigger, an ADR, its own data ownership, an asynchronous or versioned interface, failure testing, and a rollback plan. Do not split services that share a database; that is a distributed monolith, not microservices.

## 4. Product functionality and implementation roadmap

The project should be developed in working vertical slices: implement a capability end to end, verify it, then proceed.

### Phase 0 — Foundation

Completed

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

Checkpoint: foundation complete; `FOUNDATION-06` was the last foundation checkpoint. Core work continues under Phase 1.

### Phase 1 — Core URL shortening

Current milestone

This is the immediate development focus.

The seven current GitHub issues are organized as follows. CORE-04 is split into two plan steps — 04a basic create and 04b idempotent create — so each change stays reviewable; the split is a plan amendment, not a new GitHub issue.

**P0 — Required for core functionality**

**CORE-01 / GitHub #1 — Define link domain model (implemented)**

- Define the Link entity.
- ID, short code, original URL, timestamps, expiration.
- URL validation.
- Expiration semantics.
- Domain errors.
- Unit tests.
- No HTTP or database dependencies in the domain.

**CORE-02 / GitHub #2 — Database schema and migrations (implemented)**

- Create the links table.
- Add constraints and indexes.
- Ensure short-code uniqueness.
- Represent expiration and active state.
- Test migration up and rollback.

**CORE-03 / GitHub #3 — Short-code generation (implemented and committed)**

- Generate URL-safe codes.
- Use cryptographically secure randomness.
- Handle collisions: database uniqueness is the concurrency guarantee; the insert-and-retry loop belongs to CORE-04.
- Documented default length: 8 Base58 characters.
- Ensure concurrency cannot create duplicate active codes; the unique database constraint enforces this, with retry in CORE-04.

**CORE-04a / GitHub #4 — Create short-link API (basic create)**

- Start at the PostgreSQL adapter: add `sqlc.yaml` with the Goose migrations as schema input and `sql_package: "pgx/v5"`. Write the first named query, `CreateLink :one`, as an `INSERT … RETURNING` in `internal/repository/postgres/queries/`.
- Pin the `sqlc` CLI version, document `sqlc generate`, and check generated Go into `internal/repository/postgres/sqlcgen/`. Normal builds should not need the generator; once CI exists, regenerate with the pinned version and fail on drift.
- Wrap the generated query in the handwritten adapter. Translate SQLSTATE `23505` for the short-code unique constraint into the code-conflict error; the service retries generated codes and returns a conflict for custom aliases.
- Implement `POST /api/v1/links`.
- Validate destination URL.
- Support optional custom aliases.
- Return 409 for duplicate aliases.
- Support optional expiration.
- Return `201 Created` with a `Location` header and the link representation.
- Update the OpenAPI contract before implementation.
- Document request and response formats.

**CORE-04b — Idempotent create-link requests (plan amendment)**

Retries after a client timeout or disconnect must not create duplicate links. The client opts in with an `Idempotency-Key` header on `POST /api/v1/links`; without the header, behavior is unchanged. This is a deliberate expansion beyond the original issue and should be recorded on the issue when implemented.

Semantics:

- The key is an opaque, case-sensitive string of 1–255 bytes. Reject an empty or overlong key with `400 Bad Request`.
- The first request claims the key row at the start of its transaction, then creates the link and fills in the response record before committing. Claiming first is what prevents two concurrent transactions from each creating a link, and the link insert and record commit or roll back together.
- A retry with the same key and the same request fingerprint returns the stored `201 Created` response, including `Location`, with `Idempotent-Replayed: true`; no second link is created.
- A request with the same key but a different fingerprint returns `409 Conflict` with error code `idempotency_key_reuse`.
- Concurrent requests with the same key serialize on the key row in PostgreSQL; the later request waits for the first to commit, then replays. If the row lock exceeds the request timeout, return `409 Conflict` with code `idempotency_key_in_progress` so the client can retry. No in-process lock is used.
- The fingerprint is SHA-256 over the method, path, and a canonical encoding of the parsed request — not the raw bytes — so JSON whitespace and property order do not cause false conflicts.
- Keys expire after 24 hours. Expiry is enforced at read time; an expired key is ignored and may be reused, creating a new link. Physical deletion is deferred to the Phase 4 worker, with an index on `expires_at` to make cleanup cheap.
- Only committed successful responses are stored. Validation failures and transaction rollbacks leave no record, so a corrected retry proceeds normally.
- Scope the key as `(scope, key)` in the first migration. `scope` is `public` until authentication exists, then the API-key or owner identity. This is a security boundary: stored response bodies must not be replayable across tenants. Until authentication exists, clients must use high-entropy keys and accept that the namespace is shared.
- Idempotency applies only to `POST /api/v1/links` in v1. Extending it to other mutations requires its own contract decision.

Storage and placement:

- Append-only Goose migration adding `idempotency_keys`; do not fold it into the existing `links` migration.
- Table columns: `scope`, `key`, `request_hash BYTEA`, `status_code SMALLINT`, `response_body JSONB`, `response_headers JSONB`, `created_at TIMESTAMPTZ`, `expires_at TIMESTAMPTZ`; primary key `(scope, key)`.
- Implement this in the application service and repository layers, not HTTP middleware: the record must share the link-insert transaction. The handler only validates and passes the header through.
- Reuse the `pgx` transaction and bind the generated queries to it with `WithTx`, so the key operations and the link insert use the same transaction. Use `crypto/sha256` and `encoding/json` for fingerprinting and response storage; no new dependency.
- Record the replay, fingerprint, conflict, and storage semantics in an ADR as part of the portfolio baseline's ADR work.

Contract and tests:

- Update the OpenAPI contract before implementation: optional `Idempotency-Key` parameter, `Idempotent-Replayed` response header, `409` responses, and examples.
- Tests: first request versus replay; same key with a different body; concurrent requests against one database; expired key; missing key; a rollback leaves no key row; and two service instances sharing one database to prove multi-node correctness.

**CORE-05 / GitHub #5 — Redirect endpoint**

- Implement `GET /{code}`.
- Redirect existing links.
- Return 404 for unknown codes.
- Handle expired links.
- Prevent disabled links from redirecting.
- Integration-test redirect behavior.

The P0 roadmap follows the current GitHub issues with the CORE-04 amendments noted above; the milestone below is a portfolio addition.

**Milestone — portfolio baseline (after CORE-05, alongside or before CORE-06/07)**

Cross-cutting deliverables, not product features. Some can start earlier; none should wait for Phase 5.

- **CI, immediately:** GitHub Actions running formatting checks, `go vet ./...`, `go test -race ./...`, and `govulncheck ./...`. Expand with integration tests and image publishing later.
- **Containerized API:** a multi-stage Dockerfile plus an API service in Compose, so `docker compose up` runs the full stack. Migrations stay a deploy step, never an application-startup action.
- **API contract:** a checked-in `docs/openapi.yaml` for create and redirect, with request/response examples. `oapi-codegen` remains optional.
- **ADRs:** create `docs/adr/` and record the decisions already made — modular monolith, standard-library HTTP, Base58 generation, the database constraint as the uniqueness authority, application-owned timestamps, the dependency policy, and `pgx` with `sqlc`. One ADR per significant decision from here on.
- **Performance baseline:** Go benchmarks for code generation and the redirect path, plus a `k6` or `vegeta` run. Publish the numbers in the README; Phase 5 deepens the methodology.
- **First deployment:** API, PostgreSQL, and Caddy with HTTPS on the VPS, migrations applied as a deploy step, health checked, live URL in the README. This is the strongest single portfolio signal; do not wait until every feature exists.
- **README as landing page:** purpose, architecture, quickstart, API examples, configuration, trade-offs with ADR links, benchmark results, and status.

**P1 — Complete link management and request infrastructure**

**CORE-06 / GitHub #6 — CRUD and link lifecycle**

- Retrieve link metadata.
- Update link properties.
- Deactivate links.
- Respect expiration.
- List links with stable, cursor-based pagination and basic filtering; document why cursor-based rather than offset-based.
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

- API-key authentication with hashed secrets (recommended default) or token-based sessions.
- Ownership of links and authorization checks.
- Rate limiting (design here; Redis-backed implementation in Phase 3).
- Input validation and abuse prevention.
- Secure HTTP headers.
- Protection against open-redirect-related abuse and malicious URLs.

The exact authentication mechanism is not frozen; API keys are the recommended default. Select it at the start of the phase and record the decision in an ADR.

**Scope guard.** Demonstrate authentication and authorization without building an identity product. API keys with hashed secrets plus link ownership are sufficient; user registration, password reset, email verification, and social login are optional stretch goals, not Phase 2 requirements. The portfolio value is in correct authorization and secret handling, not in reimplementing an auth SaaS.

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

Candidate client: `redis/go-redis/v9`. Distributed rate limiting (Phase 6) requires Redis atomic operations; `golang.org/x/time/rate` remains a single-node tool, not a substitute.

### Phase 4 — Analytics, event broker and background processing

Planned capabilities:

- Track redirect events.
- Collect timestamps and relevant request metadata.
- Avoid blocking redirect responses on analytics writes.
- Process events asynchronously.
- Deliver events through a transactional outbox and an event broker; assume at-least-once delivery and make consumers idempotent.
- Select the broker in this phase and record the decision in an ADR; candidates are listed in §3.4.
- Propagate request and trace identifiers through events so API and worker logs and traces correlate.
- Aggregate click statistics.
- Provide link-level analytics.
- Design retention and cleanup policies.

The background worker is a separate executable but belongs to the same modular monolith project until Phase 6 extracts the analytics pipeline.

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
- Load testing, deepening the Phase 1 baseline with published methodology and p95/p99 results.
- Benchmarking.
- Database indexes and query optimization.
- Backup and restore procedures.
- Deployment automation.
- CI/CD.
- Security hardening.

Candidate tooling: `prometheus/client_golang` for metrics exposition; `golangci-lint` and `govulncheck` as CI gates; `k6` or `vegeta` for the load tests. All are evaluated under the dependency policy when this phase starts.

### Phase 6 — Distributed deployment and selective extraction (stretch)

Planned after the core product, Redis, and analytics phases are working. Purpose: demonstrate credible distributed-systems engineering without adopting microservices wholesale.

**Status: optional stretch.** Enter this phase only after Phases 1–5 are complete and a measured trigger exists — for example, analytics ingestion affecting redirect latency, or a load test exposing a specific bottleneck. Prefer deepening Phase 5 evidence over starting this phase; an executed extraction with documented evidence is stronger than several half-built distributed components.

Planned capabilities:

- Deploy two or more stateless API replicas behind a load balancer or reverse proxy, sharing one PostgreSQL primary and one Redis.
- Readiness checks and rolling deployments; migrations applied as a deploy step before new replicas start.
- Distributed rate limiting backed by Redis with atomic operations.
- Operate the analytics pipeline as an independently deployable worker or service with consumer groups, idempotent consumers, and its own data ownership; the outbox and broker were established in Phase 4.
- Document the strangler migration and its trade-offs: preserved HTTP and event contracts, the new service's data ownership, rollout, and rollback.
- OpenTelemetry tracing from the HTTP request through database and Redis access to stream consumption.
- Failure testing: kill a replica, simulate a Redis outage, force duplicate delivery, and verify the system degrades predictably.
- Load testing with published p95/p99 latency, throughput, and cache-hit-ratio evidence.
- Architecture decision records and an updated architecture diagram in the repository.

Exit criteria: multiple replicas serve traffic; analytics are processed asynchronously by an independently deployable component; traces span the whole path; extraction rationale and failure behavior are documented.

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

**Definition of done for every issue:** implementation and tests; `gofmt`, `go vet`, and `go test -race ./...` green; affected docs updated in the same change; errors classified and mapped to responses without leaking internals; no sensitive data logged; manual verification (curl, psql, or equivalent); and a focused commit message. A change you cannot explain line by line is not done.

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

When env-guarded integration tests stop being enough, evaluate `testcontainers-go` for disposable PostgreSQL instances. `go-cmp` is an optional candidate for readable assertion diffs. Neither is adopted yet; both are listed in the §3.4 candidates table.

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
- Run migrations as a deployment step, never automatically at application startup.
- Once a migration has been applied in any shared or deployed environment, never edit it; add a new migration instead. Editing an unapplied migration is acceptable only for local development.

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

**Event broker (candidate)**

Analytics delivery · private access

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

**Stage D — Horizontal scale and selective extraction**

- Two or more stateless API replicas behind a load balancer.
- Shared PostgreSQL primary and shared Redis.
- Worker pool with atomic job claiming and idempotent consumers.
- Analytics extracted into its own deployable component with its own data ownership.
- Distributed tracing and load-test evidence.
- Migrations applied once per deployment, before new replicas start; no application-startup migrations.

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
- Health checks used to detect failed deployments; readiness checks gate traffic to each replica.
- Graceful shutdown to avoid abruptly terminating requests.
- Migrations applied as a deploy step before new replicas start, never on application startup.
- Rollouts replace replicas gradually and retain a rollback path.
- No shared state in application process memory; sessions, caches, and rate limits live in PostgreSQL or Redis.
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

CI/CD is introduced progressively rather than at the end of the project: a minimal GitHub Actions pipeline starts as soon as the first write endpoint exists, and expands in Phase 5. It is not yet an implemented deployment guarantee.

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

The pipeline's static and security gates are candidates for `golangci-lint` (linting) and `govulncheck` (dependency vulnerabilities). Both are tooling, not runtime dependencies. Stage 1 (Phase 1): formatting, vet, unit and race tests, `govulncheck`. Stage 2 (Phase 5): integration tests, Docker build and publishing, deployment automation.

We should introduce automation progressively rather than spending too much time building deployment infrastructure before the core application exists.

## 8. Important decisions and things not to change casually

| Decision                          | Reason                                                     |
| --------------------------------- | ---------------------------------------------------------- |
| Modular monolith                  | Avoid unnecessary microservice complexity                  |
| PostgreSQL as source of truth     | Reliable persistence                                       |
| Redis as a supporting component   | Performance and rate limiting, not primary storage         |
| Go standard HTTP library          | Learn Go fundamentals and keep dependencies lean           |
| Dependencies as tools, not architecture | Standard library first; a narrow library only for a genuinely complex problem, with a written rationale |
| Goose migrations                  | Explicit and reviewable schema changes                     |
| Caddy                             | Straightforward reverse proxy and automatic HTTPS          |
| Docker Compose                    | Sufficient for initial development and deployment          |
| Hexagonal architecture principles | Testability and clear dependency boundaries                |
| No AWS requirement                | Keep infrastructure accessible                             |
| No premature Kubernetes           | Learn containerization and operations before orchestration |
| Incremental issues                | Avoid oversized implementations and difficult reviews      |
| Horizontal scaling over microservices | Deploy stateless replicas; avoid the microservice operational tax |
| Selective extraction via strangler fig | Add distributed capability only when a measured need appears |
| Event-driven analytics | Transactional outbox, at-least-once delivery, idempotent consumers; decouples ingestion and enables extraction |
| Observability | Structured logs, request IDs, metrics, and traces; required to debug a multi-component system |
| Database constraints for cluster-wide invariants | Correctness under concurrency across nodes |
| Idempotent create requests | Client opt-in via `Idempotency-Key`; the PostgreSQL record commits with the link, and keys are scoped per client |
| Stateless nodes, shared state in PostgreSQL and Redis | Safe multi-node deployment and restarts |
| Migrations as a deploy step, append-only once shared | Prevent multi-node migration races |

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
10. Rewriting as microservices to satisfy resume keywords; depth is a stronger hiring signal than service count.
11. Building a distributed monolith: services that share a database or make synchronous call chains.
12. Keeping correctness-critical state in process memory when the application runs on multiple nodes.
13. Running schema migrations automatically at application startup on a multi-node deployment.

## 9. CORE-03: short-code generation (implemented)

CORE-03 is implemented in `internal/domain/shortcode.go`, with external tests in `internal/domain/shortcode_test.go` and white-box alphabet invariants in `internal/domain/shortcode_internal_test.go`. The implementation and tests are committed. GitHub issue #3 remains open in the tracker until it is closed manually.

CORE-01 (domain model) and CORE-02 (database schema and migrations) are committed.

### Final implementation

The generator produces the public identifier used for redirects. Existing constraints:

- `short_code` is unique and capped at 16 characters (`VARCHAR(16)`).
- The domain accepts 1–16 characters from `[A-Za-z0-9_-]`.
- No repository or service package exists yet, so the insert path for collision retries does not exist.

The design discussion covers:

1. Why the alphabet is URL-safe and how many bits of entropy each character provides.
2. Why Base58 (58 symbols, with `0`, `O`, `I`, and `l` excluded) requires rejection sampling. `b & 0x3F` is uniform over 0–63 because 64 divides 256; rejecting 58–63 removes the remaining bias. Base64URL needs no rejection because its alphabet is exactly 64 symbols.
3. Why 8 characters is the default and how collision probability scales with existing links. Eight Base58 characters carry about 46.9 bits of entropy; at 1 million links the chance of at least one collision is roughly 0.39%, and at 10 million it is roughly 32%. The insert-retry loop remains mandatory.
4. Why `crypto/rand` is required and why `math/rand` is unacceptable even when seeded from crypto.
5. Where generation lives (domain versus a separate package) and why.
6. How collisions are handled: generate, insert, retry on unique violation; the database constraint is the concurrency guarantee, the retry is recovery.
7. Why deterministic ID encoding and in-memory counters are rejected for a public shortener. Deterministic ID encoding is reopened as a deferred counter + format-preserving-encryption idea; see below.

Final decisions:

- Alphabet: Base58 (`123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz`), 58 symbols, excluding the visually ambiguous `0`, `O`, `I`, and `l`. It is alphanumeric and therefore a subset of the domain allowlist.
- Default length: 8 (`DefaultShortCodeLength`); entropy ≈46.9 bits.
- Randomness: `crypto/rand` directly. Under Go 1.27, `crypto/rand.Read` never returns an error and crashes the process if the system source fails, so the function does not expose a reader error. This supersedes the original plan of injecting an `io.Reader`.
- Mapping: `idx := b & 0x3F`; accept `idx < 58`; reject 58–63. The rejection rate is 6/64 = 9.375%.
- Location: `internal/domain/shortcode.go`, preserving the standard-library-only domain.
- Collision retry loop: implemented in CORE-04 with the repository and service, using SQLSTATE `23505` and `errors.Is`; not implemented in CORE-03.

**Deferred alternative (December 3, 2026).** Counter + format-preserving encryption (the `TODO` noted in `shortcode.go`) would remove generated-vs-generated collisions. It is not adopted for CORE-04: it requires a separate sequence, a vetted FF1/FF3-1 implementation, and key management and rotation, and custom aliases still share the namespace, so conflict handling remains. Revisit as an ADR after the portfolio baseline if it is still interesting.

Testability note: because the generator hardcodes `crypto/rand`, the tests verify the observable contract (length, alphabet membership, invalid lengths, default length, and concurrency) rather than a fixed byte stream. Deterministic mapping and reader-failure tests require an injectable reader or an unexported generation helper.

Follow-up cleanup when the API is next touched:

- Replace the hardcoded `58` in `shortcode.go` with `len(base58Alphabet)` so a future alphabet change cannot cause an out-of-range panic or silently unused symbols.
- Consider renaming `GenerateShortCodeBase58` to `GenerateShortCode`; the exported name currently leaks the encoding, and an implementation detail should not be part of the public API contract.

### Acceptance status

- Codes are URL-safe and match the domain allowlist: met.
- Randomness comes from `crypto/rand`: met.
- Length is documented; the default is justified: met.
- Collision handling is designed and documented such that concurrent inserts cannot create duplicate codes: met; the database constraint is the guarantee and the retry is deferred to CORE-04.
- Unit tests cover deterministic mapping, length and alphabet properties, invalid lengths, reader failure, and concurrent generation under `-race`: partially met. Length/alphabet properties, invalid lengths, default length, and concurrency are covered; deterministic mapping and reader failure are not possible without an injectable reader.
- No duplicate-code assertion based on random samples: met.

## 10. What is deliberately not finalized yet?

The following decisions should be made when their relevant implementation phases arrive.

| Topic                                   | Status           |
| --------------------------------------- | ---------------- |
| Authentication mechanism                | Not finalized    |
| Password hashing library                | Not selected     |
| API token versus session design         | Not finalized    |
| Integration-test database               | `testcontainers-go` versus env-guarded Compose tests; not selected |
| API contract tooling                    | OpenAPI + `oapi-codegen`; optional |
| Redis cache invalidation strategy       | To be designed   |
| Analytics event delivery mechanism      | Not selected     |
| Worker job architecture                 | To be designed   |
| Metrics naming and dashboard design     | To be designed   |
| CI/CD deployment mechanism              | Planned (`golangci-lint` and `govulncheck` as gates) |
| Load-testing tool                       | `k6` versus `vegeta`; not selected |
| Backup storage provider                 | Not selected     |
| Production domain and TLS configuration | To be configured |
| Microservice extraction triggers | Measured evidence required; analytics first, then only redirect/read path or auth with a data-ownership design |
| Service extraction targets | No service-per-noun decomposition; shared databases are forbidden; each extraction needs its own data ownership |
| Event broker / message queue | Selected in Phase 4: Redis Streams (default candidate), NATS JetStream, RabbitMQ, or Kafka |
| Message delivery semantics | Transactional outbox + at-least-once + idempotent consumers; designed in Phase 4 |
| Short-code collision strategy | Random code + unique constraint + retry for CORE-04; counter + FPE deferred to an ADR |
| Tracing instrumentation and sampling | To be designed with OpenTelemetry in Phase 6 |
| Multi-region or multi-primary database strategy | Out of scope until a concrete need exists |
| Idempotency cleanup job | Design decided in CORE-04b; 24-hour TTL is enforced at read time, physical deletion is deferred to the Phase 4 worker |
| Readiness check contents | To be designed with database and Redis integration |

The next agent should not interpret these as permission to introduce arbitrary dependencies; apply the dependency policy in §3.4.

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
- Analytics delivered through an outbox and message queue
- Background processing
- Monitoring and observability (metrics, logs, traces)
- Production deployment
- Horizontal scaling across multiple stateless nodes
- Selective service extraction with independently deployable components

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
13. Keep the application horizontally scalable: stateless nodes, shared PostgreSQL and Redis, database constraints for cluster-wide invariants, and migrations as a deploy step.
14. Do not rewrite as microservices wholesale. Extract selectively with the strangler fig pattern only when a measured trigger appears.
15. Follow the dependency policy in §3.4: standard library first, narrow libraries only with a written rationale, and no dependencies in the domain layer.
16. Optimize for portfolio depth: finish and evidence a vertical slice before starting the next phase; GitHub issues may be reordered or amended when justified.

#### Current implementation checkpoint

`CORE-03` is the last committed checkpoint (December 2, 2026). The next planned task is `CORE-04` — create the short-link API — split into 04a (basic create) and 04b (idempotent create).

The existing application has configuration management, HTTP server setup, routing, health checks, structured logging, graceful shutdown, signal handling, HTTP timeouts, and Docker Compose PostgreSQL infrastructure. The link domain model (`internal/domain/link.go`) and the `links` schema with named integrity constraints are committed. The Base58 generator (`internal/domain/shortcode.go`) and its tests are present and committed. `go test -race ./...`, `go vet ./...`, and `gofmt` pass. Migration up/down was verified locally with Goose.

Inspect the actual repository before assuming every detail is complete.

#### Current GitHub backlog

The current Core URL Shortening milestone contains:

- #1 — 01 - Define link domain model (P0) — implemented
- #2 — Implement database schema and migrations (P0) — implemented
- #3 — Implement short-code generation (P0) — implemented and committed
- #4 — Create short-link API (P0) — next: 04a basic create, then 04b idempotency
- #5 — Implement redirect endpoint (P0)
- #6 — CRUD and link lifecycle (P1)
- #7 — Error handling and middleware (P1)

#### Immediate next task

Start with GitHub issue #4:

[https://github.com/gitgotgon/go-shorter/issues/4](https://github.com/gitgotgon/go-shorter/issues/4)

Start 04a with the `sqlc`-backed PostgreSQL adapter and its first `CreateLink` query (see §4). Then wire up the service and HTTP endpoint for custom aliases, `409 Conflict` for duplicate aliases, optional expiration, and the insert-retry-on-`23505` collision loop using `errors.Is`. Once basic create works end to end, implement 04b from the design in §4: optional `Idempotency-Key`, a PostgreSQL-backed record committed in the same transaction as the link, replay and conflict semantics, and multi-node tests.

Do not skip ahead to redirect endpoints, Redis, or analytics before the creation path works end to end.

After CORE-05, complete the portfolio baseline in §4 — CI, containerized API, OpenAPI, ADRs, performance baseline, and first deployment — before or alongside CORE-06/07. It is part of Phase 1, not optional polish.

#### Future roadmap

Phase 1: Core URL shortening.

Phase 2: Authentication and security.

Phase 3: Redis caching and performance.

Phase 4: Analytics, event broker/message queue, and background processing.

Phase 5: Production readiness, observability, load testing, CI/CD, backups, and optimization.

Phase 6: Distributed deployment, multi-node hardening, distributed tracing, and selective service extraction (optional stretch).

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
9. Update every document affected by the change: `docs/PROJECT_PLAN.md` for status and design, `AGENTS.md` for architecture and working rules, and `README.md` for project structure.
10. Summarize files changed, implementation decisions, and verification results.
11. Provide a suggested commit message.

Do not commit or push without the user's approval.

Never overwrite uncommitted user changes.

#### Mentoring requirements

The user is learning Go backend engineering and wants to understand real production engineering practices.

Do not merely generate code.

When explaining a design choice, present the background and the available options first, then the trade-offs and the recommendation. Do not lead with the recommendation and justify it afterward.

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

The initial deployment target is a Linux VPS using Docker Compose:

Internet → Caddy → Go API → PostgreSQL.

It must remain compatible with horizontal scaling: multiple stateless API replicas behind a load balancer, one PostgreSQL primary, shared Redis, and a worker pool. Redis, background workers, Prometheus, Grafana, and selective service extraction will be added incrementally.

Use persistent database storage, private networking, environment-based secrets, automated backups, HTTPS, health checks, readiness checks, and graceful shutdown. Run migrations as a deploy step before new replicas start; never migrate automatically at application startup. Do not keep correctness-critical state in process memory.

Microservices are not a goal. When a component has a genuinely different scaling profile or availability requirement, extract it incrementally with the strangler fig pattern and give it its own data ownership. Avoid a distributed monolith.

AWS is not a requirement.

#### First action

Inspect the latest state of the GitHub repository, including:

- `go.mod`
- `cmd/api/main.go`
- `internal/config`
- `internal/domain`
- `internal/http`
- `migrations`
- `compose.yaml`
- `.env.example`
- README
- `docs/PROJECT_PLAN.md`

Then assess readiness for CORE-04.

Continue from the existing implementation. Do not recreate the foundation or redesign the architecture without a concrete reason.

## 12. Project status at a glance

**Development roadmap**

| Phase                                | Status               |
| ------------------------------------ | -------------------- |
| Foundation                           | Complete             |
| Core URL shortening                  | Current phase — CORE-01..03 committed; CORE-04 next (04a basic create, 04b idempotency); CORE-05 then the portfolio baseline |
| Portfolio baseline (CI, container, OpenAPI, ADRs, deploy) | Planned after CORE-05; minimal CI can start immediately |
| Authentication and security          | Planned, with a scope guard |
| Redis and performance                | Planned              |
| Analytics, event broker and background processing | Planned — broker selected in Phase 4 |
| Operations, observability and production readiness | Planned — metrics/logs in Phase 5, tracing in Phase 6 |
| Distributed deployment and selective extraction | Optional stretch — only after Phases 1–5, with a measured trigger |

Qualitative roadmap status, not measured implementation percentages.

**My recommendation for transferring this project:** Give the next agent both this document and access to the GitHub repository. The handoff prompt provides architectural continuity, while the actual source code and GitHub issues establish what has really been implemented.

One important rule: never let the new agent assume that a planned feature is already implemented just because it appears in this roadmap.
