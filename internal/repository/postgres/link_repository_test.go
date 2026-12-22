//go:build integration

package postgres

import (
	"errors"
	"testing"
	"time"

	"github.com/gitgotgon/go-shorter/internal/domain"
)

func TestLinkRepository_CreateLink(t *testing.T) {
	repo := NewLinkRepository(setupTestPostgres(t))
	now := time.Date(2026, time.December, 21, 12, 0, 0, 0, time.UTC)
	expiresAt := now.Add(time.Hour)
	const destination = "https://example.com/articles/go"

	for _, tc := range []struct {
		name      string
		shortCode string
		expiresAt *time.Time
	}{
		{name: "without expiration", shortCode: "no-expiry"},
		{name: "with expiration", shortCode: "has-expiry", expiresAt: &expiresAt},
	} {
		t.Run(tc.name, func(t *testing.T) {
			link, err := domain.NewLink(tc.shortCode, destination, tc.expiresAt, now)
			if err != nil {
				t.Fatalf("build link failure: %v", err)
			}

			got, err := repo.CreateLink(t.Context(), link)
			if err != nil {
				t.Fatalf("CreateLink: %v", err)
			}

			if got.ID <= 0 {
				t.Errorf("ID = %d, want a positive database-generated ID", got.ID)
			}
			if got.ShortCode != link.ShortCode || got.OriginalURL != link.OriginalURL {
				t.Errorf("got code %q and URL %q, want %q and %q",
					got.ShortCode, got.OriginalURL, link.ShortCode, link.OriginalURL)
			}
			if !got.Active {
				t.Error("Active = false, want true")
			}
			if !got.CreatedAt.Equal(link.CreatedAt) || !got.UpdatedAt.Equal(link.UpdatedAt) {
				t.Errorf("got timestamps (%v, %v), want (%v, %v)",
					got.CreatedAt, got.UpdatedAt, link.CreatedAt, link.UpdatedAt)
			}
			if tc.expiresAt == nil {
				if got.ExpiresAt != nil {
					t.Errorf("ExpiresAt = %v, want nil", got.ExpiresAt)
				}
			} else if got.ExpiresAt == nil || !got.ExpiresAt.Equal(*tc.expiresAt) {
				t.Errorf("ExpiresAt = %v, want %v", got.ExpiresAt, *tc.expiresAt)
			}
		})
	}

	t.Run("duplicate short code", func(t *testing.T) {
		link, err := domain.NewLink("duplicate", destination, nil, now)
		if err != nil {
			t.Fatalf("build link failure: %v", err)
		}

		if _, err := repo.CreateLink(t.Context(), link); err != nil {
			t.Fatalf("first CreateLink: %v", err)
		}
		if _, err := repo.CreateLink(t.Context(), link); !errors.Is(err, domain.ErrShortCodeTaken) {
			t.Errorf("second CreateLink error = %v, want %v", err, domain.ErrShortCodeTaken)
		}
	})
}
