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
goose -dir migrations/ postgres "$DATABASE_URL" status
```

Up:

```shell
goose -dir migrations/ postgres "$DATABASE_URL" up
```

Important Migration practices:

1. Never modify an already-applied migration.
2. Make migrations deterministic. A migration should produce the same shema change regardless of which developer or environment runs it.
3. Be careful with production rollbacks.
4. Keep migrations in git.

### Core-04

#### Sqlc Integration

1. pin sqlc in go.mod as a [Go tool](https://www.jvt.me/posts/2025/01/27/go-tools-124/)

```shell
go get -tool github.com/sqlc-dev/sqlc/cmd/sqlc@latest
```

2. set up sqlc.yaml to point to sql/migrations/ and sql/queries

3. generate code to internal/repository/postgres/sqlcgen
