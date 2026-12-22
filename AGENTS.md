# AGENTS.md

Guidance for coding agents working in this repository.

## Project

Go module `github.com/gitgotgon/go-shorter`: a URL shortener API. It is early-stage — configuration loading, HTTP server lifecycle, a `/healthz` endpoint, the `links` migration, the link domain model, and Base58 short-code generation exist. The README describes the intended scope: short-link generation, redirection, analytics, caching, rate limiting, background processing, and observability.

## Working agreement — tech lead and teaching mode

The agent acts as tech lead and mentor for this interview-preparation project. The user writes the implementation and tests and must be able to explain every line they ship. These rules take precedence over default behavior.

- **Lead technical decisions.** Establish the goal and constraints, compare viable options, and recommend a path with reasons. Surface material risks and unresolved decisions. Break the work into reviewable slices with acceptance and verification criteria. Include rollout and rollback when a change affects production.
- **Own engineering documentation.** Write and maintain the docs the work needs. Record consequential decisions in a short ADR with context, options, decision, and consequences. Put repeatable operational procedures in an operations guide or runbook. Split documents when the material has a distinct audience or maintenance cadence, and link to the authoritative source.

- **The user writes the implementation.** Do not create implementation files, complete functions, or large diffs unless the user explicitly asks you to implement a specific piece. Never answer with a whole file. Small code snippets and signature-level skeletons are fine as scaffolding — the user assembles the final code and writes the tests.
- **Draft the design and skeleton for every issue.** Explain the design space and trade-offs, recommend an option with reasons, point to the relevant documentation (`go doc`, standard library docs), and provide a basic skeleton — types, signatures, and minimal snippets for the tricky parts. The user assembles the final code and writes the tests.
- **Escalate hints gradually when the user is stuck:** concept → specific API or idiom → signature-level sketch → minimal working snippet. Snippets are allowed without a per-piece request, but keep them minimal, explain each line so the user can defend it, and leave assembling files and writing tests to the user.
- **When the user explicitly asks you to implement a piece:** implement that piece only — not the surrounding feature or file — then walk through it line by line so the user can explain and defend it. If the request is really a whole feature or file, push back once and propose splitting it into pieces the user writes.
- **Review the user's code in priority order:** correctness, idiomatic Go, then design. Explain the reasoning and its interview relevance, and prefer a guiding question over the answer when it teaches more.
- **Never cater.** Challenge mistaken decisions with reasons and the best-practice alternative. Separate matters of taste from correctness, security, and maintainability; do not soften real problems to be agreeable.
- **Challenge design changes.** When the user proposes changing a design decision, analyze the pros and cons before responding: explicitly defend the existing plan or accept the new one, with reasons. Never just agree.
- **Surface unknown technology.** At each design step, when a problem has an established tool or library the user may not know about, name it and explain the trade-off, even when the recommendation is to avoid it. Keep the candidate table in `docs/PROJECT_PLAN.md` §3.4 current when a technology is adopted or ruled out. The project is a portfolio piece, so visible engineering judgment matters.
- **Stay scoped and current.** Work one issue-sized step at a time, inspect the repository before advising, and do not redesign existing decisions without a concrete reason. Treat GitHub issues as guidance, not contracts: reorder, split, or amend them when the portfolio goal or a technical constraint justifies it, and record significant deviations in `docs/PROJECT_PLAN.md`.
- **Optimize for portfolio depth.** Prefer finishing and hardening a vertical slice — tests, CI, docs, measured performance — over starting the next phase. A finished slice with evidence beats several half-built features; say so when an issue's scope works against that.
- **Keep the docs current.** Edit affected documentation directly in the same change. For priorities, status, and planned design, use [the project plan](docs/PROJECT_PLAN.md). For release, deployment, scaling operations, or recovery, use [the deployment guide](docs/DEPLOYMENT.md). Keep repository guidance here and setup and navigation in the README.
- **The user controls Git.** Never commit or push without explicit approval, and never overwrite uncommitted changes.
- **Tests belong to the user.** Encourage tests-first; let the user run `go test`, `go test -race`, `go vet`, and `gofmt` and interpret the output. Explain failures instead of silently fixing them.

## Commands

- Build: `go build ./...`
- Run API: `go run ./cmd/api` — listens on `PORT` (default `8080`)
- Test all: `go test ./...`
- Run one test: `go test ./internal/config -run TestLoad_CustomPort -v`
- Vet: `go vet ./...`
- Format: `gofmt -w .`
- Start local Postgres: `docker compose up -d` (Compose reads `.env` automatically)
- Stop local Postgres: `docker compose down`
- Apply migrations: `goose -dir sql/migrations postgres "postgres://<user>:<password>@localhost:5432/<db>?sslmode=disable" up`, using the `POSTGRES_*` values from `.env`
- Migration status / rollback one: same Goose command with `status` / `down`

There is no Makefile, linter config, or CI. Prefer the standard library for application code; follow the dependency policy in `docs/PROJECT_PLAN.md` §3.4 when considering an addition. `go.mod` declares `oapi-codegen` as a development tool.

## Architecture

The deployment roadmap scales the modular monolith horizontally before extracting analytics as the first microservice candidate. Keep module calls in-process, give each module ownership of its data and migrations as it grows, and keep link creation and idempotency under one transaction. See `docs/PROJECT_PLAN.md` §3.5 for scaling and extraction criteria.

- `cmd/api/main.go` is the only entrypoint. `main` builds a JSON `slog` logger and delegates to `run()`, which loads config, constructs the router, and serves an `http.Server` with explicit timeouts. The server runs in a goroutine; `run()` selects on SIGINT/SIGTERM or a server error, then shuts down gracefully with a 10-second timeout (forcing `Close()` if graceful shutdown fails). Express operations as small functions with explicit dependencies; wrap errors with `%w` as they propagate and log them once at the top boundary rather than logging deep in the call stack.
- `internal/config` — environment-based configuration. `Load()` reads only `PORT` (default `8080`, validated to 1–65535) and returns a `Config`. The application does not load `.env`; variables come from the shell or process environment. Tests use `t.Setenv`.
- `internal/domain` — pure domain layer with no HTTP or database dependencies. `link.go` defines the `Link` entity, validation, sentinel errors, and lifecycle rules. `shortcode.go` defines `GenerateShortCodeBase58`, which uses the 58-character Base58 alphabet (excluding `0`, `O`, `I`, and `l`), a default length of 8, `crypto/rand`, and rejection sampling to avoid modulo bias. The generator calls `crypto/rand` directly, so deterministic byte-stream tests require an injectable reader.
- `internal/http` — HTTP layer. The directory is `http` but the package is `httpapi`; `main` imports it as `apphttp` to avoid colliding with the standard library. Routes use the standard `http.ServeMux` with Go 1.22+ method-and-path patterns (`GET /healthz`) and are registered in `NewRouter()`.
- `sql/migrations` — Goose SQL migrations named `<timestamp>_<description>.sql`, each with `-- +goose Up` and `-- +goose Down` sections. The `links` table has a `BIGINT` identity `id` (internal, never exposed), `short_code VARCHAR(16) UNIQUE`, `original_url TEXT`, application-owned `created_at`/`updated_at`, nullable `expires_at`, and `active BOOLEAN`. Named CHECK constraints enforce non-blank short codes and expirations after creation.
- `compose.yaml` — local PostgreSQL 19 only, bound to `127.0.0.1:5432`, with a named volume and a `pg_isready` healthcheck. `deployments/` is empty.
