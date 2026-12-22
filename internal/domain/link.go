// Package domain defines the core business entities and their invariants.
//
// It must not import HTTP, database, or other infrastructure packages.
// Validation lives in [NewLink]; persistence adapters are responsible for
// translating between these types and their storage representation.
package domain

import (
	"errors"
	"fmt"
	"net/url"
	"time"
)

// Limits enforced by [NewLink].
const (
	// MaxShortCodeLength is the maximum short code length in bytes. It matches
	// the links.short_code VARCHAR(16) column.
	MaxShortCodeLength = 16

	// MaxURLLength is the maximum accepted original URL length in bytes.
	MaxURLLength = 2048
)

// ErrShortCodeTaken reports that a link with the same short code already exists.
var ErrShortCodeTaken = errors.New("short code already taken")

// Errors returned by [NewLink]. Use [errors.Is] to classify them.
var (
	// ErrInvalidShortCode is returned when a short code is empty, too long, or
	// contains characters outside `[A-Za-z0-9_-]`.
	ErrInvalidShortCode = errors.New("invalid short code")

	// ErrInvalidURL is returned when an original URL is empty, too long, not
	// an absolute http or https URL, or missing a host.
	ErrInvalidURL = errors.New("invalid URL")

	// ErrExpirationNotInFuture is returned when a non-nil expiration is not
	// strictly after the creation time.
	ErrExpirationNotInFuture = errors.New("expiration must be in the future")
)

// Link is a shortened URL and its lifecycle state.
//
// Create links with [NewLink], which enforces the invariants below. Fields are
// exported so a persistence adapter can rehydrate a Link from a stored row;
// code that builds a Link any other way is responsible for preserving the same
// invariants. Treat a Link as immutable once created.
type Link struct {
	// ID is the internal storage identity. It is zero for a link that has not
	// been persisted and is never exposed to API clients.
	ID int64

	// ShortCode is the public identifier used to route redirects. NewLink
	// guarantees it is 1-16 ASCII characters from `[A-Za-z0-9_-]`. Short codes
	// are case-sensitive and treated as immutable after creation.
	ShortCode string

	// OriginalURL is the validated destination. NewLink guarantees it is an
	// absolute http or https URL with a non-empty host and at most
	// [MaxURLLength] bytes.
	OriginalURL string

	// CreatedAt is when the link was created, in UTC. It never changes.
	CreatedAt time.Time

	// UpdatedAt is when the link was last modified, in UTC.
	UpdatedAt time.Time

	// ExpiresAt is the instant at which the link stops redirecting, in UTC.
	// The link is expired at and after this instant. A nil ExpiresAt means the
	// link never expires.
	ExpiresAt *time.Time

	// Active reports whether the link is enabled. An inactive link never
	// redirects, even before it expires.
	Active bool
}

// NewLink validates its inputs and returns a new active Link.
//
// shortCode must be 1-16 ASCII characters from `[A-Za-z0-9_-]`. originalURL
// must be an absolute http or https URL with a non-empty host and at most
// [MaxURLLength] bytes. Inputs are validated as given: NewLink does not trim
// whitespace, and it currently accepts URLs containing userinfo
// (user:password@host).
//
// expiresAt is optional. A nil value means the link never expires. A non-nil
// value must be strictly after now; it is copied and normalized to UTC, so
// later changes to the caller's value do not affect the link.
//
// now is the reference time used to validate expiresAt and to set `CreatedAt`
// and `UpdatedAt`; callers normally pass time.Now().UTC(). Supplying it
// explicitly keeps NewLink deterministic and testable.
//
// On failure NewLink returns the zero Link and an error matching one of
// [ErrInvalidShortCode], [ErrInvalidURL], or [ErrExpirationNotInFuture]; use
// [errors.Is] to classify the cause. On success the returned Link has a zero
// ID, which the storage layer assigns when it persists the link.
func NewLink(
	shortCode, originalURL string,
	expiresAt *time.Time,
	now time.Time,
) (Link, error) {
	// validations
	if err := validateShortCode(shortCode); err != nil {
		return Link{}, err
	}

	if err := validateOriginalURL(originalURL); err != nil {
		return Link{}, err
	}

	ts := now.UTC()

	var expires *time.Time
	if expiresAt != nil {
		t := expiresAt.UTC()
		expires = &t
	}

	if expires != nil && !expires.After(ts) {
		return Link{}, ErrExpirationNotInFuture
	}

	// build the link
	link := Link{
		ShortCode:   shortCode,
		OriginalURL: originalURL,
		CreatedAt:   ts,
		UpdatedAt:   ts,
		ExpiresAt:   expires,
		Active:      true,
	}
	return link, nil
}

// IsExpired reports whether the link has expired at now. A link is expired at
// and after its `ExpiresAt` instant; a nil ExpiresAt never expires.
func (l Link) IsExpired(now time.Time) bool {
	return l.ExpiresAt != nil && !l.ExpiresAt.After(now)
}

// CanRedirect reports whether a request arriving at now may follow the link.
// It requires the link to be `Active` and not expired, and does not report
// why a link cannot be followed.
func (l Link) CanRedirect(now time.Time) bool {
	return l.Active && !l.IsExpired(now)
}

func validateShortCode(shortCode string) error {
	if shortCode == "" {
		return fmt.Errorf("short code is empty: %w", ErrInvalidShortCode)
	}
	if len(shortCode) > MaxShortCodeLength {
		return fmt.Errorf("short code exceeds %d characters: %w", MaxShortCodeLength, ErrInvalidShortCode)
	}
	for i := 0; i < len(shortCode); i++ {
		if !isShortCodeChar(shortCode[i]) {
			return fmt.Errorf("short code contains invalid character %q: %w", shortCode[i], ErrInvalidShortCode)
		}
	}
	return nil
}

// isShortCodeChar reports whether c is allowed in a short code: [A-Za-z0-9_-].
func isShortCodeChar(c byte) bool {
	switch {
	case 'a' <= c && c <= 'z',
		'A' <= c && c <= 'Z',
		'0' <= c && c <= '9',
		c == '-', c == '_':
		return true
	default:
		return false
	}
}

func validateOriginalURL(raw string) error {
	if raw == "" {
		return fmt.Errorf("empty URL: %w", ErrInvalidURL)
	}
	if len(raw) > MaxURLLength {
		return fmt.Errorf("length %d exceeds maximum %d: %w", len(raw), MaxURLLength, ErrInvalidURL)
	}

	u, err := url.Parse(raw)
	if err != nil {
		return fmt.Errorf("parse URL: %w", ErrInvalidURL)
	}
	// Allowlist, blocks 'javascript:', 'mailto:', 'data:', etc...
	if u.Scheme != "http" && u.Scheme != "https" {
		return fmt.Errorf("unsupported scheme %q: %w", u.Scheme, ErrInvalidURL)
	}
	if u.Hostname() == "" {
		return fmt.Errorf("missing host: %w", ErrInvalidURL)
	}
	return nil
}
