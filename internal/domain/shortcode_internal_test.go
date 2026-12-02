package domain

import "testing"

func TestShortCodeAlphabet_UniformityInvariant(t *testing.T) {
	const wantSize = 64

	if len(shortCodeAlphabet) != wantSize {
		t.Fatalf("len(shortCodeAlphabet) = %d, want %d", len(shortCodeAlphabet), wantSize)
	}
	if 256%len(shortCodeAlphabet) != 0 {
		t.Fatalf("256 %% len(shortCodeAlphabet) = %d, want 0; modulo mapping would be biased", 256%len(shortCodeAlphabet))
	}

	seen := make(map[rune]struct{}, len(shortCodeAlphabet))
	for _, r := range shortCodeAlphabet {
		if _, ok := seen[r]; ok {
			t.Fatalf("shortCodeAlphabet contains duplicate character %q", r)
		}
		seen[r] = struct{}{}
	}
	if len(seen) != wantSize {
		t.Fatalf("shortCodeAlphabet contains %d distinct characters, want %d", len(seen), wantSize)
	}
}
