package random

import (
	"strings"
	"testing"
)

func TestGenerateRandomString(t *testing.T) {
	t.Run("prefix and charset", func(t *testing.T) {
		got, err := GenerateRandomString("user_", 12)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !strings.HasPrefix(got, "user_") {
			t.Fatalf("expected prefix user_, got %q", got)
		}
		suffix := strings.TrimPrefix(got, "user_")
		if len(suffix) != 12 {
			t.Fatalf("expected suffix length 12, got %d", len(suffix))
		}
		for _, r := range suffix {
			if !strings.ContainsRune(charset, r) {
				t.Fatalf("unexpected character %q in %q", r, got)
			}
		}
	})

	t.Run("zero length returns prefix only", func(t *testing.T) {
		got, err := GenerateRandomString("pre_", 0)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "pre_" {
			t.Fatalf("expected pre_, got %q", got)
		}
	})

	t.Run("empty prefix and uniqueness", func(t *testing.T) {
		a, err := GenerateRandomString("", 16)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		b, err := GenerateRandomString("", 16)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if a == b {
			t.Fatalf("expected distinct random strings, got %q twice", a)
		}
	})
}

func TestGenerateRandomBase62String(t *testing.T) {
	t.Run("length and base62 charset", func(t *testing.T) {
		got, err := GenerateRandomBase62String(24)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(got) != 24 {
			t.Fatalf("expected length 24, got %d", len(got))
		}
		for _, r := range got {
			if !strings.ContainsRune(base62Charset, r) {
				t.Fatalf("unexpected char %q in %q", r, got)
			}
		}
	})

	t.Run("zero length returns empty string", func(t *testing.T) {
		got, err := GenerateRandomBase62String(0)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "" {
			t.Fatalf("expected empty string, got %q", got)
		}
	})

	t.Run("consecutive values differ", func(t *testing.T) {
		a, err := GenerateRandomBase62String(16)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		b, err := GenerateRandomBase62String(16)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if a == b {
			t.Fatalf("expected distinct base62 strings, got %q twice", a)
		}
	})
}

func TestGenerateFromCharset(t *testing.T) {
	t.Run("custom charset", func(t *testing.T) {
		custom := "ABC123"
		got, err := GenerateFromCharset(custom, 20)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(got) != 20 {
			t.Fatalf("expected length 20, got %d", len(got))
		}
		for _, r := range got {
			if !strings.ContainsRune(custom, r) {
				t.Fatalf("unexpected char %q in %q", r, got)
			}
		}
	})

	t.Run("empty charset returns error when length > 0", func(t *testing.T) {
		if _, err := GenerateFromCharset("", 5); err == nil {
			t.Fatal("expected error for empty charset")
		}
	})

	t.Run("negative length returns error", func(t *testing.T) {
		if _, err := GenerateFromCharset("abc", -1); err == nil {
			t.Fatal("expected error for negative length")
		}
	})

	t.Run("zero length returns empty string", func(t *testing.T) {
		got, err := GenerateFromCharset("abc", 0)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "" {
			t.Fatalf("expected empty string, got %q", got)
		}
	})
}
