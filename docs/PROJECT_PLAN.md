# go-shorter project plan

This document tracks the project roadmap, current checkpoint, and architectural decisions. The [deployment guide](DEPLOYMENT.md) covers production operations. The [working agreement](../AGENTS.md) defines how the maintainer and the agent collaborate.

It is written as a handoff document for another AI coding agent. The goal is to give that agent enough context to continue development without redesigning the project, repeating completed work, or making assumptions that conflict with our decisions.

**Project identity**

- **Repository:** [github.com/gitgotgon/go-shorter](https://github.com/gitgotgon/go-shorter)
- **Language:** Go
- **Architecture:** Production-oriented modular monolith
- **Database:** PostgreSQL
- **Cache:** Redis
- **Deployment:** Docker Compose and Caddy on one VPS, followed by stateless modular-monolith replicas and incremental microservice extraction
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
11. Horizontal scaling of the modular monolith, followed by incremental microservice decomposition. Use the scaled monolith as the baseline for each extraction.

The modular monolith ships the core product and establishes a production baseline. Phase 6 scales that same application horizontally to measure capacity and expose shared bottlenecks. Phase 7 then demonstrates incremental microservice decomposition, starting with analytics as the preferred candidate. Benchmark the proposed split against operating the worker separately within the monolith and record the expected gain in throughput, isolation, or operating cost.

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
- Organize modules around responsibilities as they appear. Link management owns creation, aliases, lifecycle changes, and idempotency. In the monolith, redirects resolve links through a narrow lookup operation, and analytics consumes redirect events.
- Keep direct Go calls at module seams. Define small interfaces where callers need them and keep HTTP, generated SQL types, and storage details inside their adapters. Put process wiring in the entrypoints.
- Use a single PostgreSQL instance initially. Give each module one owner for its tables, migrations, and writes. Keep link creation and its idempotency record in the same transaction. When analytics arrives, let it own aggregates and consume events instead of reading link tables directly.
- Cover outcomes at module interfaces, including conflict, expiration, cancellation, and dependency failures where applicable. Those tests establish the behavior to preserve when an implementation moves to a separate process.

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
- When a domain write must publish an event, persist it in an outbox within the same PostgreSQL transaction. Redirects are read-only, so Phase 4 must choose how to accept click events and define what happens when intake is unavailable. Use at-least-once delivery after durable acceptance and make consumers idempotent.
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

**Why `sqlc` now:** CORE-04a introduces the first PostgreSQL queries, so adopting it there avoids writing and then replacing manual parameter binding and row scanning. Handwritten `pgx` alone would have fewer moving parts for one insert, but typed bindings are more useful as CORE-04b adds transactional queries and CORE-05 adds lookups. Unlike an ORM, `sqlc` keeps SQL explicit. The trade-off is a pinned generator and a CI check to keep generated code in sync. `pgx` still owns connections and transactions; Goose still applies migrations. The handwritten adapter maps generated types and database errors at its boundary; neither leaks into the service or domain. See [ADR 0001](adr/0001-use-sqlc-for-postgresql-access.md).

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

| Milestone | Topology | What it demonstrates |
| --- | --- | --- |
| First deployment (§4 portfolio baseline) | Caddy → one Go API process → PostgreSQL on one VPS | Repeatable releases, HTTPS, migrations, and a create/redirect baseline |
| Horizontal scaling (Phase 6) | Load balancer → multiple stateless Go API replicas, with shared PostgreSQL and Redis and a separately scalable worker pool | Replica replacement, cross-node correctness, and the capacity and cost of scaling each workload |
| Microservice decomposition (Phase 7) | Replicated modular monolith plus an independently deployed analytics service with its own datastore | Independent rollout and scaling, explicit data ownership, and isolation from analytics failures |

Use the same application image and public API contract across replica counts. PostgreSQL remains the single authority for link writes and uniqueness. Redis backs shared rate limits and cache entries. Define cache fallback and rate-limit outage behavior explicitly, and make readiness reflect dependencies needed to serve traffic. Size connection pools across all replicas and workers against the PostgreSQL connection budget.

Use the strangler fig pattern to move one responsibility at a time. Analytics is the first candidate because it already has an asynchronous interface and a worker whose backlog and resource consumption can be measured. Its extracted service owns analytics storage and migrations. Separate databases and credentials can start on one PostgreSQL instance to fit the VPS budget. Measure shared CPU, I/O, and failure exposure before claiming infrastructure isolation.

Keep link creation, alias uniqueness, lifecycle, and idempotency together. Evaluate redirect extraction only if the scaled monolith shows that redirects need independent scaling. The redirect service would consume link changes and maintain a local projection of destination, expiration, and active state. Its design needs a measurable bound on stale updates and deactivations, a replay strategy, and explicit behavior when the projection falls behind. Keep redirects independent of a synchronous call to link management. Evaluate authentication separately if product ownership or release needs justify it.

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

- Let link management own the create operation, collision policy, and persistence. Pass the request context through to PostgreSQL and keep database errors and generated types inside the adapter. This operation stays local when analytics is extracted.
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

- Keep redirect resolution behind a narrow Go operation that applies expiration and active-state rules. Pass the request context through to storage and cover these rules at the operation's interface. Add event intake when analytics work starts in Phase 4.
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
- **ADRs:** `docs/adr/` is established; [ADR 0001](adr/0001-use-sqlc-for-postgresql-access.md) records the `pgx` with `sqlc` decision. Record the remaining established decisions — modular monolith, standard-library HTTP, Base58 generation, the database constraint as the uniqueness authority, application-owned timestamps, and the dependency policy — as individual ADRs. One ADR per significant decision from here on.
- **Performance baseline:** Go benchmarks for code generation and the redirect path, plus a `k6` or `vegeta` run. Record the workload, host resources, replica count, and connection pool settings so Phase 6 can repeat the run. Publish the numbers in the README.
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

Candidate client: `redis/go-redis/v9`. Use Redis atomic operations for shared rate limits and verify the aggregate limit across replicas in Phase 6. `golang.org/x/time/rate` operates within one process.

### Phase 4 — Analytics, event broker and background processing

Planned capabilities:

- Track redirect events.
- Collect timestamps and relevant request metadata.
- Avoid blocking redirect responses on analytics writes.
- Process events asynchronously.
- Decide the click-ingestion durability and latency budget. A redirect has no link write to pair with an outbox insert. Compare bounded-time broker publication with a durable intake and relay. Record the redirect behavior during intake failure and measure any dropped events. Use a transactional outbox for events coupled to link changes when those events are introduced.
- Define a versioned event envelope with a stable event ID, link identifier, and occurrence time. Specify compatibility, retention, and replay before another deployable consumes the stream.
- Give analytics its own aggregate tables and have the worker use the event payload. Make deduplication and the aggregate update atomic, then acknowledge the broker message after commit. Test replay, worker interruption, and duplicate delivery.
- Select the broker in this phase and record the decision in an ADR; candidates are listed in §3.4.
- Propagate request and trace identifiers through events so API and worker logs and traces correlate.
- Aggregate click statistics.
- Provide link-level analytics.
- Design retention and cleanup policies.

Run the worker as a separate executable and scale it independently while it still shares the monolith release. Its measured resource usage and backlog inform the Phase 7 extraction decision.

### Phase 5 — Operations, performance and production readiness

Planned capabilities:

- Prometheus metrics.
- Grafana dashboards.
- Latency and error rates by operation (create, redirect, and analytics where exposed).
- Worker throughput, consumer lag, retries, dropped click events, and datastore saturation.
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

### Phase 6 — Horizontal scaling of the modular monolith

1. Record single-replica throughput, p95/p99 latency, errors, database connections and saturation, Redis hit rate, and worker lag under a repeatable mix of creates and redirects. Define the capacity and latency targets before comparing runs.
2. Deploy two or more replicas of the same image behind Caddy or a load balancer. Start on the VPS to validate routing and shared-state correctness. Use distinct hosts if the experiment requires additional hardware capacity or host-failure tolerance. Record the host layout with the results.
3. Test duplicate aliases and idempotency across replicas, distributed rate limits, and worker replay. Exercise rolling replacement, replica loss, a Redis outage, and recovery from a worker outage. Run schema migrations once per release and use additive changes while old and new replicas coexist.
4. Repeat the baseline workload and report throughput, tail latency, error rate, resource usage, and the next bottleneck. Add OpenTelemetry tracing across HTTP, datastore calls, and stream processing so Phase 7 has visibility before the first cutover.

Exit criteria: multiple replicas serve traffic, correctness and failure tests pass, and the benchmark records both the gain from replicas and the constraint that remains. Single-host results establish process-level behavior. Host resilience requires a separate multi-host test.

### Phase 7 — Incremental microservice decomposition

1. Use Phase 6 results to establish an extraction goal, such as keeping redirect latency within target while analytics catches up under load. Write an ADR comparing the existing separately scalable worker with an independently released service that owns its data. Record the expected improvement, operating cost, and acceptance criteria.
2. Extract analytics first if it can demonstrate the goal. Keep the existing public HTTP contract. Deploy the new consumer with its own credentials, datastore, migrations, and release pipeline. If analytics results are exposed over HTTP, define a versioned read interface and its timeout and availability contract.
3. Backfill from a consistent snapshot with a known stream position, or replay retained events into the new datastore. Run a separate consumer group during validation so the current worker keeps serving. Compare counts and lag at a common position, accounting for duplicates and late events.
4. Switch analytics reads to the new service after it catches up. Keep the prior read path and consumer available for the rollback window. Exercise reversal and verify that the older store can catch up within that window. Retire the old path after the agreed window and reconciliation.
5. Repeat the scaled-monolith benchmark and independently vary analytics capacity. Test broker and analytics datastore failures, verify the declared redirect degradation behavior, and record latency, lag, recovery time, and operating cost. Use the results to decide whether another extraction earns its own milestone.

Exit criteria: analytics can be deployed, scaled, and rolled back independently, it owns its data, and the before/after evidence records whether the extraction met its stated goal.

**Roadmap note:** These later phases are the agreed product direction. They are not all represented by currently opened GitHub issues. The actual GitHub backlog should be expanded incrementally as each phase approaches.

## 5. Development workflow

The [working agreement](../AGENTS.md#working-agreement--tech-lead-and-teaching-mode) assigns implementation and verification to the maintainer and technical guidance, review, and documentation to the agent.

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

   The agent compares options, recommends an approach, and drafts a skeleton and acceptance criteria. Record consequential decisions in an ADR and agree on verification before implementation.
4. **Implement incrementally**

   The maintainer writes the implementation and tests in reviewable increments.
5. **Verify**

   The maintainer runs the relevant checks. The agent helps interpret results and identify gaps.
6. **Review**

   The agent reviews correctness first, then idiomatic Go and design, and updates affected engineering documentation.
7. **Commit and update GitHub**

   The agent drafts a commit message and records remaining work. The maintainer controls commits, pushes, and issue updates.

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

For production topology, VPS constraints, rollout, backups, and CI/CD, see the [deployment guide](DEPLOYMENT.md).

## 8. Important decisions and things not to change casually

| Decision                          | Reason                                                     |
| --------------------------------- | ---------------------------------------------------------- |
| Modular monolith first            | Ship and measure the core product with in-process module calls |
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
| Horizontal scaling before decomposition | Measure replicated-monolith capacity and identify the remaining bottleneck |
| Incremental microservice decomposition | Use the strangler fig pattern and compare one extraction against the scaled baseline |
| Event-driven analytics | Durable click intake, at-least-once delivery, and idempotent consumers provide a seam for extraction |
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
| Microservice extraction gates | Phase 6 baseline, a measurable goal for analytics, and evidence before further splits |
| Service extraction targets | Analytics first. Require explicit data ownership and independently managed schemas, migrations, and credentials for each extraction. |
| Event broker / message queue | Selected in Phase 4: Redis Streams (default candidate), NATS JetStream, RabbitMQ, or Kafka |
| Message delivery semantics | At-least-once after durable acceptance, idempotent consumption, and an outbox for events coupled to writes |
| Short-code collision strategy | Random code + unique constraint + retry for CORE-04; counter + FPE deferred to an ADR |
| Tracing instrumentation and sampling | To be designed with OpenTelemetry in Phase 6 |
| Multi-region or multi-primary database strategy | Out of scope until a concrete need exists |
| Idempotency cleanup job | Design decided in CORE-04b; 24-hour TTL is enforced at read time, physical deletion is deferred to the Phase 4 worker |
| Readiness check contents | To be designed with database and Redis integration |

The next agent should not interpret these as permission to introduce arbitrary dependencies; apply the dependency policy in §3.4.

## 11. Instructions for the next AI coding agent

Start with the [tech-lead working agreement](../AGENTS.md#working-agreement--tech-lead-and-teaching-mode). Then check the working tree and recent commits against the [current checkpoint](#2-current-repository-state-and-progress) and the [implementation roadmap](#4-product-functionality-and-implementation-roadmap).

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
| Horizontal scaling of the modular monolith | Planned in Phase 6, after production readiness |
| Incremental microservice decomposition | Planned in Phase 7, gated by the Phase 6 baseline and an extraction goal |

Qualitative roadmap status, not measured implementation percentages.
