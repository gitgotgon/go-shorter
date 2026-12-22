//go:build integration

package postgres

import (
	"context"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/testcontainers/testcontainers-go"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
)

func setupTestPostgres(t *testing.T) *pgxpool.Pool {
	t.Helper()

	goose, err := exec.LookPath("goose")
	if err != nil {
		t.Fatalf("find Goose on PATH: %v", err)
	}

	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
	defer cancel()

	// Setup postgres testcontainers
	container, err := tcpostgres.Run(ctx, "postgres:19",
		tcpostgres.WithDatabase("go_shorter_test"),
		tcpostgres.BasicWaitStrategies(),
	)
	testcontainers.CleanupContainer(t, container)
	if err != nil {
		t.Fatalf("start PostgreSQL container: %v", err)
	}

	dsn, err := container.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatalf("get test database connection string: %v", err)
	}

	// Run gooes migrations
	migrations := filepath.Join("..", "..", "..", "sql", "migrations")
	cmd := exec.CommandContext(ctx, goose, "-env", "none", "-dir", migrations, "up")
	cmd.Env = append(cmd.Environ(), "GOOSE_DRIVER=postgres", "GOOSE_DBSTRING="+dsn)
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("apply Goose migrations: %v\n%s", err, output)
	}

	// Connect to contianer vis conn pool
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("open test pool: %v", err)
	}
	t.Cleanup(pool.Close)
	if err := pool.Ping(ctx); err != nil {
		t.Fatalf("ping test database: %v", err)
	}
	return pool
}
