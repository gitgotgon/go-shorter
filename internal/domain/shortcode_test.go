package domain_test

import (
	"strings"
	"sync"
	"testing"

	"github.com/gitgotgon/go-shorter/internal/domain"
)

// base58Alphabet mirrors the public contract for generated short codes.
// It intentionally duplicates the implementation alphabet so a change in the
// generator's symbol set fails these tests instead of silently passing.
const base58Alphabet = "123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz"

// GenerateShortCodeBase58 currently uses crypto/rand directly, so these tests
// verify the observable contract rather than a fixed byte stream. Deterministic
// mapping and reader-failure tests require an injectable randomness source.

func TestGenerateShortCodeBase58_LengthAndAlphabet(t *testing.T) {
	for n := 1; n <= domain.MaxShortCodeLength; n++ {
		for range 100 {
			code, err := domain.GenerateShortCodeBase58(n)
			if err != nil {
				t.Fatalf("GenerateShortCodeBase58(%d) error = %v, want nil", n, err)
			}
			assertValidBase58Code(t, code, n)
		}
	}
}

func TestGenerateShortCodeBase58_DefaultLength(t *testing.T) {
	code, err := domain.GenerateShortCodeBase58(domain.DefaultShortCodeLength)
	if err != nil {
		t.Fatalf("GenerateShortCodeBase58(%d) error = %v, want nil", domain.DefaultShortCodeLength, err)
	}
	assertValidBase58Code(t, code, domain.DefaultShortCodeLength)
}

func TestGenerateShortCodeBase58_InvalidLength(t *testing.T) {
	tests := []struct {
		name string
		n    int
	}{
		{name: "zero", n: 0},
		{name: "negative", n: -1},
		{name: "above maximum", n: domain.MaxShortCodeLength + 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			code, err := domain.GenerateShortCodeBase58(tt.n)
			if err == nil {
				t.Fatalf("GenerateShortCodeBase58(%d) error = nil, want non-nil", tt.n)
			}
			if code != "" {
				t.Errorf("GenerateShortCodeBase58(%d) = %q, want empty string", tt.n, code)
			}
		})
	}
}

func TestGenerateShortCodeBase58_Concurrent(t *testing.T) {
	const goroutines = 50

	codes := make([]string, goroutines)
	errs := make([]error, goroutines)
	var wg sync.WaitGroup
	wg.Add(goroutines)

	for i := range goroutines {
		go func(i int) {
			defer wg.Done()
			codes[i], errs[i] = domain.GenerateShortCodeBase58(domain.DefaultShortCodeLength)
		}(i)
	}
	wg.Wait()

	for i := range codes {
		if errs[i] != nil {
			t.Fatalf("goroutine %d: GenerateShortCodeBase58() error = %v, want nil", i, errs[i])
		}
		assertValidBase58Code(t, codes[i], domain.DefaultShortCodeLength)
	}
}

// assertValidBase58Code checks the public format contract for a generated code.
func assertValidBase58Code(t *testing.T, code string, wantLen int) {
	t.Helper()

	if len(code) != wantLen {
		t.Fatalf("code length = %d, want %d", len(code), wantLen)
	}
	for i := 0; i < len(code); i++ {
		if !strings.ContainsRune(base58Alphabet, rune(code[i])) {
			t.Fatalf("code %q contains invalid character %q at index %d", code, code[i], i)
		}
	}
}
