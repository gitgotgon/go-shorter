package domain_test

import (
	"bytes"
	"crypto/rand"
	"errors"
	"io"
	"strings"
	"sync"
	"testing"

	"github.com/gitgotgon/go-shorter/internal/domain"
)

// urlSafeAlphabet mirrors the public contract for generated short codes.
const urlSafeAlphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-_"

func TestGenerateShortCode_Deterministic(t *testing.T) {
	input := []byte{0, 1, 2, 63, 64, 255, 7}
	const want = "ABC_A_H"

	code, err := domain.GenerateShortCode(bytes.NewReader(input), len(input))
	if err != nil {
		t.Fatalf("GenerateShortCode() error = %v, want nil", err)
	}
	if code != want {
		t.Errorf("GenerateShortCode() = %q, want %q", code, want)
	}
}

func TestGenerateShortCode_ShortReads(t *testing.T) {
	input := []byte{0, 1, 2, 63, 64, 255, 7}
	const want = "ABC_A_H"

	code, err := domain.GenerateShortCode(&oneByteReader{data: input}, len(input))
	if err != nil {
		t.Fatalf("GenerateShortCode() error = %v, want nil", err)
	}
	if code != want {
		t.Errorf("GenerateShortCode() = %q, want %q", code, want)
	}
}

func TestGenerateShortCode_LengthAndAlphabet(t *testing.T) {
	lengths := []int{1, domain.DefaultShortCodeLength, domain.MaxShortCodeLength}

	for _, n := range lengths {
		for range 200 {
			code, err := domain.GenerateShortCode(rand.Reader, n)
			if err != nil {
				t.Fatalf("GenerateShortCode(rand.Reader, %d) error = %v, want nil", n, err)
			}
			assertValidShortCode(t, code, n)
		}
	}
}

func TestGenerateShortCode_InvalidLength(t *testing.T) {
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
			code, err := domain.GenerateShortCode(rand.Reader, tt.n)
			if err == nil {
				t.Fatalf("GenerateShortCode(rand.Reader, %d) error = nil, want non-nil", tt.n)
			}
			if code != "" {
				t.Errorf("GenerateShortCode(rand.Reader, %d) = %q, want empty string", tt.n, code)
			}
		})
	}
}

func TestGenerateShortCode_ReadError(t *testing.T) {
	sentinel := errors.New("random source failed")

	code, err := domain.GenerateShortCode(failingReader{err: sentinel}, domain.DefaultShortCodeLength)
	if err == nil {
		t.Fatal("GenerateShortCode() error = nil, want non-nil")
	}
	if code != "" {
		t.Errorf("GenerateShortCode() = %q, want empty string", code)
	}
	if !errors.Is(err, sentinel) {
		t.Errorf("GenerateShortCode() error = %v, want errors.Is(_, sentinel)", err)
	}
}

func TestGenerateShortCode_Concurrent(t *testing.T) {
	const goroutines = 50

	codes := make([]string, goroutines)
	errs := make([]error, goroutines)
	var wg sync.WaitGroup
	wg.Add(goroutines)

	for i := range goroutines {
		go func(i int) {
			defer wg.Done()
			codes[i], errs[i] = domain.GenerateShortCode(rand.Reader, domain.DefaultShortCodeLength)
		}(i)
	}
	wg.Wait()

	for i := range codes {
		if errs[i] != nil {
			t.Fatalf("goroutine %d: GenerateShortCode() error = %v, want nil", i, errs[i])
		}
		assertValidShortCode(t, codes[i], domain.DefaultShortCodeLength)
	}
}

// assertValidShortCode checks the public format contract for a generated code.
func assertValidShortCode(t *testing.T, code string, wantLen int) {
	t.Helper()

	if len(code) != wantLen {
		t.Fatalf("code length = %d, want %d", len(code), wantLen)
	}
	for i := 0; i < len(code); i++ {
		if !strings.ContainsRune(urlSafeAlphabet, rune(code[i])) {
			t.Fatalf("code %q contains invalid character %q at index %d", code, code[i], i)
		}
	}
}

// oneByteReader returns one byte per Read to exercise short-read handling.
type oneByteReader struct {
	data []byte
}

func (r *oneByteReader) Read(p []byte) (int, error) {
	if len(r.data) == 0 {
		return 0, io.EOF
	}
	p[0] = r.data[0]
	r.data = r.data[1:]
	return 1, nil
}

type failingReader struct {
	err error
}

func (r failingReader) Read([]byte) (int, error) {
	return 0, r.err
}
