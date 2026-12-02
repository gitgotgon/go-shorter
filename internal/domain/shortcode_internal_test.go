package domain

import (
	"strings"
	"testing"
)

func TestBase58Alphabet_Invariants(t *testing.T) {
	const (
		wantSize  = 58
		maskSpace = 64 // 6-bit index space: 0..63
		ambiguous = "0OIl"
	)

	if len(base58Alphabet) != wantSize {
		t.Fatalf("len(base58Alphabet) = %d, want %d", len(base58Alphabet), wantSize)
	}
	// Rejection sampling does not require divisibility, but the 6-bit mask
	// only works when every symbol fits in the 0..63 index space.
	if len(base58Alphabet) > maskSpace {
		t.Fatalf("len(base58Alphabet) = %d, want <= %d for the 6-bit mask", len(base58Alphabet), maskSpace)
	}

	seen := make(map[rune]struct{}, wantSize)
	for _, r := range base58Alphabet {
		if _, ok := seen[r]; ok {
			t.Fatalf("base58Alphabet contains duplicate character %q", r)
		}
		seen[r] = struct{}{}

		if strings.ContainsRune(ambiguous, r) {
			t.Fatalf("base58Alphabet contains ambiguous character %q", r)
		}
		if !isASCIIAlphanumeric(r) {
			t.Fatalf("base58Alphabet contains non-alphanumeric character %q", r)
		}
	}
	if len(seen) != wantSize {
		t.Fatalf("base58Alphabet contains %d distinct characters, want %d", len(seen), wantSize)
	}
}

func TestDefaultShortCodeLength_InRange(t *testing.T) {
	if DefaultShortCodeLength < 1 || DefaultShortCodeLength > MaxShortCodeLength {
		t.Fatalf("DefaultShortCodeLength = %d, want in [1, %d]", DefaultShortCodeLength, MaxShortCodeLength)
	}
}

func isASCIIAlphanumeric(r rune) bool {
	return r >= '0' && r <= '9' ||
		r >= 'A' && r <= 'Z' ||
		r >= 'a' && r <= 'z'
}
