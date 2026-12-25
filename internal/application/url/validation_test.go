package url

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	domainurl "github.com/phamvlap/shortly-api/internal/domain/url"
)

func TestNormalizeAndValidateTitle(t *testing.T) {
	t.Run("nil returns nil", func(t *testing.T) {
		got, err := NormalizeAndValidateTitle(nil)
		if err != nil || got != nil {
			t.Fatalf("expected (nil, nil), got (%v, %v)", got, err)
		}
	})

	t.Run("whitespace-only normalizes to nil", func(t *testing.T) {
		raw := "   \t\n  "
		got, err := NormalizeAndValidateTitle(&raw)
		if err != nil || got != nil {
			t.Fatalf("expected (nil, nil), got (%v, %v)", got, err)
		}
	})

	t.Run("trims valid title", func(t *testing.T) {
		raw := "  Product Launch  "
		got, err := NormalizeAndValidateTitle(&raw)
		if err != nil || got == nil || *got != "Product Launch" {
			t.Fatalf("expected trimmed title, got (%v, %v)", got, err)
		}
	})

	t.Run("rejects title exceeding max length", func(t *testing.T) {
		raw := strings.Repeat("a", domainurl.MaxTitleLength+1)
		_, err := NormalizeAndValidateTitle(&raw)
		if !errors.Is(err, domainurl.ErrInvalidTitle) {
			t.Fatalf("expected ErrInvalidTitle, got %v", err)
		}
	})
}

func TestValidateExpiresAt(t *testing.T) {
	now := time.Date(2026, 12, 25, 10, 0, 0, 0, time.UTC)

	t.Run("nil is allowed", func(t *testing.T) {
		if err := ValidateExpiresAt(nil, now); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("future beyond 1 minute is allowed", func(t *testing.T) {
		future := now.Add(2 * time.Minute)
		if err := ValidateExpiresAt(&future, now); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("past or within 1 minute is rejected", func(t *testing.T) {
		for _, ts := range []time.Time{now.Add(-time.Hour), now, now.Add(30 * time.Second), now.Add(time.Minute)} {
			ts := ts
			if err := ValidateExpiresAt(&ts, now); !errors.Is(err, domainurl.ErrInvalidExpiresAt) {
				t.Fatalf("expected ErrInvalidExpiresAt for %v, got %v", ts, err)
			}
		}
	})
}

func TestNormalizeAndValidateTagIDs(t *testing.T) {
	t.Run("deduplicates preserving order", func(t *testing.T) {
		id1, id2 := uuid.New(), uuid.New()
		got, err := NormalizeAndValidateTagIDs([]uuid.UUID{id1, id2, id1})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(got) != 2 || got[0] != id1 || got[1] != id2 {
			t.Fatalf("unexpected deduplicated IDs: %+v", got)
		}
	})

	t.Run("rejects nil UUID", func(t *testing.T) {
		_, err := NormalizeAndValidateTagIDs([]uuid.UUID{uuid.New(), uuid.Nil})
		if !errors.Is(err, domainurl.ErrInvalidTagIDs) {
			t.Fatalf("expected ErrInvalidTagIDs, got %v", err)
		}
	})

	t.Run("rejects more than max tags", func(t *testing.T) {
		ids := make([]uuid.UUID, domainurl.MaxTagsPerURL+1)
		for i := range ids {
			ids[i] = uuid.New()
		}
		_, err := NormalizeAndValidateTagIDs(ids)
		if !errors.Is(err, domainurl.ErrInvalidTagIDs) {
			t.Fatalf("expected ErrInvalidTagIDs, got %v", err)
		}
	})
}
