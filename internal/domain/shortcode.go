package domain

import (
	"fmt"
	"io"
)

const (
	// RFC 4648 §5 URL-safe alphabet, 64 characters
	shortCodeAlphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-_"

	// number of characters in the generated shortcode
	DefaultShortCodeLength = 7
)

// GenerateShortCode returns a cryptographically random short code of n characters drawn uniformly from the URL-safe alphabet.
// r must be a cryptographically secure source in production.
func GenerateShortCode(r io.Reader, n int) (string, error) {
	if n < 1 || n > MaxShortCodeLength {
		return "", fmt.Errorf("short code length %d out of range [1, %d]", n, MaxShortCodeLength)
	}

	buf := make([]byte, n)
	if _, err := io.ReadFull(r, buf); err != nil {
		return "", fmt.Errorf("read random bytes: %w", err)
	}
	for i, b := range buf {
		buf[i] = shortCodeAlphabet[b%byte(len(shortCodeAlphabet))]
	}
	return string(buf), nil
}
