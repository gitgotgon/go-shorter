package domain_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/gitgotgon/go-shorter/internal/domain"
)

// testNow is a fixed reference time so every assertion is deterministic.
var testNow = time.Date(2026, time.December, 2, 12, 0, 0, 0, time.UTC)

func timePtr(t time.Time) *time.Time { return &t }

// urlOfLength returns a valid URL of exactly n bytes.
func urlOfLength(n int) string {
	const prefix = "https://example.com/"
	return prefix + strings.Repeat("a", n-len(prefix))
}

func TestNewLink_Valid(t *testing.T) {
	tests := []struct {
		name        string
		shortCode   string
		originalURL string
		expiresAt   *time.Time
	}{
		{
			name:        "minimal link",
			shortCode:   "abc123",
			originalURL: "https://example.com",
		},
		{
			name:        "uppercase scheme",
			shortCode:   "aBc-12_",
			originalURL: "HTTPS://example.com/path?q=1#frag",
		},
		{
			name:        "ipv6 host",
			shortCode:   "abc",
			originalURL: "http://[::1]:8080",
		},
		{
			name:        "short code at max length",
			shortCode:   strings.Repeat("a", domain.MaxShortCodeLength),
			originalURL: "https://example.com",
		},
		{
			name:        "url at max length",
			shortCode:   "abc",
			originalURL: urlOfLength(domain.MaxURLLength),
		},
		{
			name:        "expiration one nanosecond after now",
			shortCode:   "abc",
			originalURL: "https://example.com",
			expiresAt:   timePtr(testNow.Add(time.Nanosecond)),
		},
		{
			name:        "expiration in future",
			shortCode:   "abc",
			originalURL: "https://example.com",
			expiresAt:   timePtr(testNow.Add(24 * time.Hour)),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			link, err := domain.NewLink(tt.shortCode, tt.originalURL, tt.expiresAt, testNow)
			if err != nil {
				t.Fatalf("NewLink() error = %v, want nil", err)
			}

			if link.ID != 0 {
				t.Errorf("ID = %d, want 0", link.ID)
			}
			if link.ShortCode != tt.shortCode {
				t.Errorf("ShortCode = %q, want %q", link.ShortCode, tt.shortCode)
			}
			if link.OriginalURL != tt.originalURL {
				t.Errorf("OriginalURL = %q, want %q", link.OriginalURL, tt.originalURL)
			}
			if !link.Active {
				t.Error("Active = false, want true")
			}
			if !link.CreatedAt.Equal(testNow) {
				t.Errorf("CreatedAt = %v, want %v", link.CreatedAt, testNow)
			}
			if link.CreatedAt.Location() != time.UTC {
				t.Errorf("CreatedAt location = %v, want UTC", link.CreatedAt.Location())
			}
			if !link.UpdatedAt.Equal(testNow) {
				t.Errorf("UpdatedAt = %v, want %v", link.UpdatedAt, testNow)
			}
			if link.UpdatedAt.Location() != time.UTC {
				t.Errorf("UpdatedAt location = %v, want UTC", link.UpdatedAt.Location())
			}

			if tt.expiresAt == nil {
				if link.ExpiresAt != nil {
					t.Errorf("ExpiresAt = %v, want nil", link.ExpiresAt)
				}
				return
			}
			if link.ExpiresAt == nil {
				t.Fatal("ExpiresAt = nil, want non-nil")
			}
			if !link.ExpiresAt.Equal(*tt.expiresAt) {
				t.Errorf("ExpiresAt = %v, want %v", link.ExpiresAt, *tt.expiresAt)
			}
			if link.ExpiresAt.Location() != time.UTC {
				t.Errorf("ExpiresAt location = %v, want UTC", link.ExpiresAt.Location())
			}
		})
	}
}

func TestNewLink_Invalid(t *testing.T) {
	tests := []struct {
		name        string
		shortCode   string
		originalURL string
		expiresAt   *time.Time
		wantErr     error
	}{
		{
			name:        "empty short code",
			shortCode:   "",
			originalURL: "https://example.com",
			wantErr:     domain.ErrInvalidShortCode,
		},
		{
			name:        "short code over max length",
			shortCode:   strings.Repeat("a", domain.MaxShortCodeLength+1),
			originalURL: "https://example.com",
			wantErr:     domain.ErrInvalidShortCode,
		},
		{
			name:        "short code with slash",
			shortCode:   "abc/def",
			originalURL: "https://example.com",
			wantErr:     domain.ErrInvalidShortCode,
		},
		{
			name:        "short code with space",
			shortCode:   "abc def",
			originalURL: "https://example.com",
			wantErr:     domain.ErrInvalidShortCode,
		},
		{
			name:        "short code with dot",
			shortCode:   "abc.def",
			originalURL: "https://example.com",
			wantErr:     domain.ErrInvalidShortCode,
		},
		{
			name:        "short code non-ASCII",
			shortCode:   "äbc",
			originalURL: "https://example.com",
			wantErr:     domain.ErrInvalidShortCode,
		},
		{
			name:        "empty URL",
			shortCode:   "abc",
			originalURL: "",
			wantErr:     domain.ErrInvalidURL,
		},
		{
			name:        "relative URL",
			shortCode:   "abc",
			originalURL: "example.com",
			wantErr:     domain.ErrInvalidURL,
		},
		{
			name:        "javascript scheme",
			shortCode:   "abc",
			originalURL: "javascript:alert(1)",
			wantErr:     domain.ErrInvalidURL,
		},
		{
			name:        "ftp scheme",
			shortCode:   "abc",
			originalURL: "ftp://example.com",
			wantErr:     domain.ErrInvalidURL,
		},
		{
			name:        "scheme-relative URL",
			shortCode:   "abc",
			originalURL: "//example.com",
			wantErr:     domain.ErrInvalidURL,
		},
		{
			name:        "missing host",
			shortCode:   "abc",
			originalURL: "http://",
			wantErr:     domain.ErrInvalidURL,
		},
		{
			name:        "missing hostname",
			shortCode:   "abc",
			originalURL: "http://:8080",
			wantErr:     domain.ErrInvalidURL,
		},
		{
			name:        "URL over max length",
			shortCode:   "abc",
			originalURL: urlOfLength(domain.MaxURLLength + 1),
			wantErr:     domain.ErrInvalidURL,
		},
		{
			name:        "invalid URL escape",
			shortCode:   "abc",
			originalURL: "http://example.com/%zz",
			wantErr:     domain.ErrInvalidURL,
		},
		{
			name:        "URL with trailing space",
			shortCode:   "abc",
			originalURL: "https://example.com ",
			wantErr:     domain.ErrInvalidURL,
		},
		{
			name:        "expiration in the past",
			shortCode:   "abc",
			originalURL: "https://example.com",
			expiresAt:   timePtr(testNow.Add(-time.Nanosecond)),
			wantErr:     domain.ErrExpirationNotInFuture,
		},
		{
			name:        "expiration exactly now",
			shortCode:   "abc",
			originalURL: "https://example.com",
			expiresAt:   timePtr(testNow),
			wantErr:     domain.ErrExpirationNotInFuture,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			link, err := domain.NewLink(tt.shortCode, tt.originalURL, tt.expiresAt, testNow)
			if err == nil {
				t.Fatalf("NewLink() error = nil, want %v", tt.wantErr)
			}
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("NewLink() error = %v, want errors.Is(_, %v)", err, tt.wantErr)
			}
			if link != (domain.Link{}) {
				t.Errorf("NewLink() link = %+v, want zero Link", link)
			}
		})
	}
}

func TestNewLink_NormalizesTimesToUTC(t *testing.T) {
	loc := time.FixedZone("UTC+9", 9*60*60)
	localNow := testNow.In(loc)
	localExpiry := testNow.Add(24 * time.Hour).In(loc)

	link, err := domain.NewLink("abc", "https://example.com", &localExpiry, localNow)
	if err != nil {
		t.Fatalf("NewLink() error = %v, want nil", err)
	}

	if !link.CreatedAt.Equal(testNow) {
		t.Errorf("CreatedAt = %v, want instant %v", link.CreatedAt, testNow)
	}
	if link.CreatedAt.Location() != time.UTC {
		t.Errorf("CreatedAt location = %v, want UTC", link.CreatedAt.Location())
	}
	if !link.UpdatedAt.Equal(testNow) {
		t.Errorf("UpdatedAt = %v, want instant %v", link.UpdatedAt, testNow)
	}
	if link.UpdatedAt.Location() != time.UTC {
		t.Errorf("UpdatedAt location = %v, want UTC", link.UpdatedAt.Location())
	}
	if link.ExpiresAt == nil {
		t.Fatal("ExpiresAt = nil, want non-nil")
	}
	if !link.ExpiresAt.Equal(testNow.Add(24 * time.Hour)) {
		t.Errorf("ExpiresAt = %v, want instant %v", link.ExpiresAt, testNow.Add(24*time.Hour))
	}
	if link.ExpiresAt.Location() != time.UTC {
		t.Errorf("ExpiresAt location = %v, want UTC", link.ExpiresAt.Location())
	}
}

func TestNewLink_CopiesExpiration(t *testing.T) {
	original := testNow.Add(24 * time.Hour)
	expiresAt := original

	link, err := domain.NewLink("abc", "https://example.com", &expiresAt, testNow)
	if err != nil {
		t.Fatalf("NewLink() error = %v, want nil", err)
	}

	// The caller reuses its variable; the link must keep the original instant.
	expiresAt = expiresAt.Add(48 * time.Hour)

	if link.ExpiresAt == nil {
		t.Fatal("ExpiresAt = nil, want non-nil")
	}
	if !link.ExpiresAt.Equal(original) {
		t.Errorf("ExpiresAt = %v, want %v: caller mutation must not affect the link", link.ExpiresAt, original)
	}
}

func TestLink_IsExpired(t *testing.T) {
	tests := []struct {
		name      string
		expiresAt *time.Time
		now       time.Time
		want      bool
	}{
		{
			name:      "nil expiration never expires",
			expiresAt: nil,
			now:       testNow,
			want:      false,
		},
		{
			name:      "before expiration",
			expiresAt: timePtr(testNow.Add(time.Nanosecond)),
			now:       testNow,
			want:      false,
		},
		{
			name:      "exactly at expiration",
			expiresAt: timePtr(testNow),
			now:       testNow,
			want:      true,
		},
		{
			name:      "after expiration",
			expiresAt: timePtr(testNow.Add(-time.Nanosecond)),
			now:       testNow,
			want:      true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			link := domain.Link{ExpiresAt: tt.expiresAt}
			if got := link.IsExpired(tt.now); got != tt.want {
				t.Errorf("IsExpired(%v) = %v, want %v", tt.now, got, tt.want)
			}
		})
	}
}

func TestLink_CanRedirect(t *testing.T) {
	tests := []struct {
		name      string
		active    bool
		expiresAt *time.Time
		now       time.Time
		want      bool
	}{
		{
			name:      "active and unexpired",
			active:    true,
			expiresAt: timePtr(testNow.Add(time.Hour)),
			now:       testNow,
			want:      true,
		},
		{
			name:      "active and never expires",
			active:    true,
			expiresAt: nil,
			now:       testNow,
			want:      true,
		},
		{
			name:      "active and expired",
			active:    true,
			expiresAt: timePtr(testNow),
			now:       testNow,
			want:      false,
		},
		{
			name:      "inactive and unexpired",
			active:    false,
			expiresAt: timePtr(testNow.Add(time.Hour)),
			now:       testNow,
			want:      false,
		},
		{
			name:      "inactive and never expires",
			active:    false,
			expiresAt: nil,
			now:       testNow,
			want:      false,
		},
		{
			name:      "zero value link",
			active:    false,
			expiresAt: nil,
			now:       testNow,
			want:      false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			link := domain.Link{Active: tt.active, ExpiresAt: tt.expiresAt}
			if got := link.CanRedirect(tt.now); got != tt.want {
				t.Errorf("CanRedirect(%v) = %v, want %v", tt.now, got, tt.want)
			}
		})
	}
}
