package domain

import (
	"crypto/rand"
	"fmt"
)

const (
	// 58 characters
	base58Alphabet = "123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz"
	// number of characters in the generated shortcode
	DefaultShortCodeLength = 8
)

// GenerateShortCodeBase58() returns a cryptographically secure short code of n characters
// TODO change to Counter + Encryption (FPE / Block Cipher) for 0 collision.
func GenerateShortCodeBase58(n int) (string, error) {
	if n <= 0 || n > MaxShortCodeLength {
		return "", fmt.Errorf("short code length %d out of range [1, %d]", n, MaxShortCodeLength)
	}

	out := make([]byte, n)
	// Over-allocate slightly to account for ~9.4% rejection rate (6 / 64)
	buf := make([]byte, n+(n/4)+4)

	filled := 0
	for filled < n {
		rand.Read(buf)
		for _, b := range buf {
			idx := b & 0x3F // Mask to 6 bits (0..63)
			// Reject 58..63 to eliminate modulo bias.
			if idx < 58 {
				out[filled] = base58Alphabet[idx]
				filled++
				if filled == n {
					break
				}
			}
		}
	}

	return string(out), nil
}
