// Package postgres implements PostgreSQL-backed repositories.
package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/gitgotgon/go-shorter/internal/domain"
	"github.com/gitgotgon/go-shorter/internal/repository/postgres/sqlcgen"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

// LinkRepository persists links in PostgreSQL.
type LinkRepository struct {
	queries *sqlcgen.Queries
}

// NewLinkRepository constructs a link repository using pool for database access.
func NewLinkRepository(pool *pgxpool.Pool) *LinkRepository {
	return &LinkRepository{queries: sqlcgen.New(pool)}
}

// CreateLink inserts link and returns the row created by PostgreSQL.
func (r *LinkRepository) CreateLink(ctx context.Context, link domain.Link) (domain.Link, error) {
	created, err := r.queries.CreateLink(ctx, sqlcgen.CreateLinkParams{
		ShortCode:   link.ShortCode,
		OriginalUrl: link.OriginalURL,
		CreatedAt:   timestamptz(link.CreatedAt),
		UpdatedAt:   timestamptz(link.UpdatedAt),
		ExpiresAt:   nullableTimestamptz(link.ExpiresAt),
	})
	if err != nil {
		if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok {
			if pgErr.Code == "23505" && pgErr.ConstraintName == "links_short_code_key" {
				// postgres error code unique_violation
				return domain.Link{}, domain.ErrShortCodeTaken
			}
		}
		return domain.Link{}, fmt.Errorf("insert link: %w", err)
	}

	if !created.CreatedAt.Valid || !created.UpdatedAt.Valid {
		return domain.Link{}, fmt.Errorf("insert link: PostgreSQL returned a null required timestamp")
	}

	var expiresAt *time.Time
	if created.ExpiresAt.Valid {
		expires := created.ExpiresAt.Time.UTC()
		expiresAt = &expires
	}

	return domain.Link{
		ID:          created.ID,
		ShortCode:   created.ShortCode,
		OriginalURL: created.OriginalUrl,
		CreatedAt:   created.CreatedAt.Time.UTC(),
		UpdatedAt:   created.UpdatedAt.Time.UTC(),
		ExpiresAt:   expiresAt,
		Active:      created.Active,
	}, nil
}

func timestamptz(value time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: value.UTC(), Valid: true}
}

func nullableTimestamptz(value *time.Time) pgtype.Timestamptz {
	if value == nil {
		return pgtype.Timestamptz{}
	}
	return timestamptz(*value)
}
