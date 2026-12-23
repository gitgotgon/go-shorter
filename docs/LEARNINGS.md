#### Migrations with Goose

> POSTGRES is in a local container

Batch setting environment variables using `set` and `source`, instead of `export` each entry in .env line by line.

```Bash
set -a # enables Bash's allexport option, which means automatically export all subsequently created or modified variables to child processes.
source .env # read `.env` and create variables in the current shell.
set +a # disables `allexport` option

or

set -a; . ./.env; set +a
```

Connection string:

```Bash
export DATABASE_URL="postgres://${POSTGRES_USER}:${POSTGRES_PASSWORD}@localhost:5432/${POSTGRES_DB}?sslmode=disable"
```

Connect from host:

```Bash
psql "$DATABASE_URL" -c "SELECT current_database();"
```

Check status:

```Bash
goose -dir sql/migrations postgres "$DATABASE_URL" status
```

Up:

```shell
goose -dir sql/migrations postgres "$DATABASE_URL" up
```

Important Migration practices:

1. Never modify an already-applied migration.
2. Make migrations deterministic. A migration should produce the same shema change regardless of which developer or environment runs it.
3. Be careful with production rollbacks.
4. Keep migrations in git.

### CORE-04

#### How we set up the pieces

Run the commands below from the repository root. The dependency commands record how we added the tools and libraries. On an existing checkout, Go uses the versions already recorded in `go.mod`.

1. **Write the API contract.** Define the create request, public response, status codes, and examples in `api/openapi.yaml`. The spec also describes redirects and idempotency, which are separate implementation steps. [OpenAPI contract](../api/openapi.yaml)
2. **Pin the generator.** Register sqlc as a Go tool so contributors use the module version recorded in the repo. [Go module](../go.mod)

    ```sh
    go get -tool github.com/sqlc-dev/sqlc/cmd/sqlc@v1.31.1
    ```

3. **Connect the schema and queries.** In the root `sqlc.yaml`, set `engine: postgresql`, `schema: sql/migrations/`, and `queries: sql/queries/`. Under `gen.go`, use `sql_package: pgx/v5`, `package: sqlcgen`, and `out: internal/repository/postgres/sqlcgen`. Add the `-- name: CreateLink :one` query and run `go tool sqlc generate`. Generation reads the migration files and can run before starting PostgreSQL. [sqlc config](../sqlc.yaml) · [CreateLink query](../sql/queries/links.sql)
4. **Wrap the generated query.** Put the handwritten adapter in `internal/repository/postgres/link_repository.go`. Its constructor passes a `*pgxpool.Pool` to `sqlcgen.New`. Its `CreateLink` method takes a context and a `domain.Link`, converts them into the generated call, then maps the returned row and errors back to domain types. [PostgreSQL adapter](../internal/repository/postgres/link_repository.go)
5. **Add the PostgreSQL Testcontainers module.** The setup helper imports the PostgreSQL module to start the database and the core package to register container cleanup. [Testcontainers ADR](adr/0002-use-testcontainers-for-postgresql-tests.md)

    ```sh
    go get github.com/testcontainers/testcontainers-go/modules/postgres@v0.45.0
    ```

6. **Give the repository tests a fresh database.** Put `setupTestPostgres` in `postgres_setup_test.go` and use the `integration` build tag on both test files. The helper starts `postgres:19`, waits for readiness, and gets a connection URL from the container. It passes that URL to the Goose subprocess, applies `sql/migrations`, then opens and pings the pool. `TestLinkRepository_CreateLink` calls setup once and shares the pool across its subtests. Start Docker, put Goose on your `PATH`, and use the command in the README. The helper supplies the test connection URL itself. [Test setup](../internal/repository/postgres/postgres_setup_test.go) · [Run the tests](../README.md#postgresql-integration-tests)

7. **oapi-codegen**
   OpenAPI specification defined what the API looks like. Handler define what the API does.

#### API first and SQL first fit together

OpenAPI defines what clients send and receive. For `POST /api/v1/links`, the contract specifies `201 Created` with a `Location` header, `422 invalid_url` for an invalid destination, and `409 alias_taken` for a taken custom alias. The domain model can carry the database ID while the HTTP response leaves it out. sqlc defines the Go types needed to execute database queries. Changes to those generated types stay inside the PostgreSQL adapter. [OpenAPI contract](../api/openapi.yaml)

#### From a Goose migration to a typed query

Goose applies schema changes to PostgreSQL. sqlc reads the same migrations in `sql/migrations/` and the handwritten queries in `sql/queries/`. It generates typed pgx bindings in `internal/repository/postgres/sqlcgen/`. pgx provides connections and transactions at runtime. Keeping the SQL visible makes it easy to explain what PostgreSQL executes. Generation saves the manual parameter binding and row scanning that plain pgx would require. The trade-off is keeping generated files in sync. [sqlc ADR](adr/0001-use-sqlc-for-postgresql-access.md)

The repository pins sqlc as a Go tool in `go.mod`. Use the first command to see the selected module version and the second to regenerate from the repository root. Commit changes to queries or migrations together with the updated bindings.

```sh
go list -m github.com/sqlc-dev/sqlc
go tool sqlc generate
```

`CreateLink :one` uses `INSERT … RETURNING` to return the inserted row in one database call. PostgreSQL assigns the ID and applies the default active state. The adapter maps a nil expiration to SQL `NULL` and reads it back as nil. Listing the returned columns explicitly keeps the result shape deliberate.

#### Constraint violations and logging

PostgreSQL's unique constraint is what prevents two concurrent requests from claiming the same code. Both requests could pass a check made before the insert. The adapter matches SQLSTATE `23505` and the constraint name `links_short_code_key` before returning `domain.ErrShortCodeTaken`. The planned service uses `errors.Is` to recognize that outcome. It can retry a generated code collision or report that a requested alias is taken.

For an unexpected database error, the adapter wraps the cause with `%w` and returns it. The HTTP boundary can log an unexpected request failure once, with request context, while `main` handles process errors. A collision that the service retries successfully is an example of why the adapter leaves the logging decision to its caller. [PostgreSQL adapter](../internal/repository/postgres/link_repository.go)

#### What the integration tests prove

One parent test starts a disposable PostgreSQL container through `setupTestPostgres`. The helper runs the actual Goose migrations, opens a pgx pool, and registers cleanup. The pool closes before the container is removed. The subtests use distinct short codes and cover successful inserts with and without expiration, plus a duplicate insert that exercises the real constraint and error translation. A fake database error could exercise the Go branch but would miss a mismatch with the actual constraint name. [Repository tests](../internal/repository/postgres/link_repository_test.go)

The `integration` build tag keeps Docker and Goose out of a normal unit test run. Testcontainers adds startup time and requires Docker, while giving each test run a clean database without a shared test volume. [Test command](../README.md#postgresql-integration-tests) · [Testcontainers ADR](adr/0002-use-testcontainers-for-postgresql-tests.md) · [Testcontainers guide](https://testcontainers.com/guides/getting-started-with-testcontainers-for-go/)

#### Next transaction to explain

CORE-04b plans to put link creation and the idempotency record in one transaction. Binding sqlc queries to the same pgx transaction with `WithTx` lets both writes commit or roll back together. The existing OpenAPI contract describes replay behavior, while the current repository tests cover basic creation. [CORE-04 plan](PROJECT_PLAN.md#phase-1--core-url-shortening)
