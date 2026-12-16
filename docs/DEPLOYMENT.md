# Production deployment

This document describes the planned production topology, release workflow, backups, and CI/CD. The first deployment targets a Linux VPS with Docker Compose and Caddy. See the [roadmap](PROJECT_PLAN.md#4-product-functionality-and-implementation-roadmap) for milestone order and exit criteria.

## Production topology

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

## VPS considerations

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

## Deployment stages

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

**Stage D — Replicated modular monolith (Phase 6)**

- Route traffic to two or more ready replicas of the same API image. Keep PostgreSQL and Redis private and size connection pools for peak replica and worker counts.
- Validate on the VPS first. Add hosts when testing hardware scaling or host resilience. Include the proxy and shared datastores in any availability claim.
- Publish the benchmark and failure-test results before starting the extraction rollout.

**Stage E — First extracted microservice (Phase 7)**

- Deploy analytics independently with its own datastore credentials and migrations. Use the broker for intake and preserve the existing public HTTP contract.
- Backfill or replay, verify the new service alongside the existing worker, then cut over with a tested reversal.
- Add infrastructure for analytics only where observed resource contention or availability requirements justify it. Docker Compose remains the starting point. A managed datastore or an orchestrator such as Kubernetes can address specific multi-host operating needs at the cost of additional infrastructure and operational work.

## Production deployment workflow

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
- Rollouts drain and replace replicas gradually. Expand the schema before deploying code that needs it, then remove old schema elements in a later release after the rollback window.
- No shared state in application process memory; sessions, caches, and rate limits live in PostgreSQL or Redis.
- Database backup restoration tested periodically.

## Backup strategy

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

## CI/CD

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
