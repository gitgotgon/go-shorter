# ADR 0002 — Use Testcontainers for PostgreSQL integration tests

**Status** Accepted

## Context

Repository tests need PostgreSQL to verify that the queries, schema constraints, and error translation work together. Tests need a known schema and a clean database on each run.

## Options

- Use a dedicated database on the development Compose server. This reuses the running instance and requires contributors to create, migrate, and clean the test database.
- Add a test Compose service. This isolates PostgreSQL in a separate container and requires a separate lifecycle command.
- Use Testcontainers for Go. The test controls startup and cleanup and requires a Docker runtime to run.

## Decision

Use the Testcontainers PostgreSQL module for repository integration tests. Use the same PostgreSQL image tag as local development and run the existing Goose CLI against the container to apply `sql/migrations`. Include these tests when the `integration` build tag is set.

## Consequences

Each test that calls the setup helper gets a fresh PostgreSQL instance and a mapped port. The test closes the pool and removes the container through Go test cleanup. Integration test runs need Docker and Goose on the host and incur container startup time. See the [README](../../README.md#postgresql-integration-tests) for the command.
