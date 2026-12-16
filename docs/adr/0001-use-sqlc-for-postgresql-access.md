# ADR 0001: Use sqlc for PostgreSQL access

- **Status:** Accepted
- **Date:** 2026-12-15

## Context

CORE-04a introduces the first PostgreSQL queries. The service needs database access that is maintainable as link creation, idempotency transactions, and redirect lookups are added. The project also aims to demonstrate explicit SQL and sound PostgreSQL engineering rather than abstracting query behavior away.

The project uses Goose for schema migrations and plans to use `pgx/v5` with `pgxpool` for runtime connections and transactions. Typed query bindings are useful at the repository boundary, but the domain and application service should not depend on generated database types.

## Options considered

1. **Handwritten `pgx` calls:** fewest tools for the first insert, but every query requires manual argument binding, row scanning, and ongoing compile-time checks by hand.
2. **An ORM such as GORM, ent, or Bun:** can speed up common CRUD operations and may provide higher-level modeling, but introduces a larger abstraction and can make SQL behavior less visible. That does not fit this project's SQL-first learning and review goals.
3. **sqlc with handwritten SQL:** generates typed Go methods and models from SQL queries and schema input while keeping SQL explicit. It adds a pinned build-time tool and a regeneration workflow.

## Decision

Use sqlc to generate typed Go bindings for handwritten PostgreSQL queries. Use `pgx/v5` (`pgxpool`) for runtime database access and transactions, and Goose for migrations. Keep generated code inside the PostgreSQL repository adapter; map generated types and database errors there so they do not leak into application or domain packages.

Pin the sqlc generator version, check generated code into `internal/repository/postgres/sqlcgen/`, and document the generation command. Once CI is established, regenerate with the pinned version and fail on generated-code drift. Use the Goose migrations as sqlc schema input where supported by the configured sqlc version.

## Consequences

- SQL remains reviewable and query behavior remains explicit.
- Query parameters and result shapes are checked through generated Go bindings, reducing manual scanning and mapping code.
- The project must maintain the generator version and regenerate checked-in code when queries or schema inputs change.
- Generated bindings do not replace database integration tests, query planning, transaction design, migration discipline, or SQLSTATE handling.
- `pgx` continues to own connections and transactions; Goose continues to own schema changes. sqlc is a build-time tool, not a runtime dependency.

## Reconsider when

Revisit this decision if generated bindings create more maintenance cost than value for the actual query set, if a different database access approach materially improves the service, or if the repository boundary cannot contain generated types cleanly. Record any change in a superseding ADR.
