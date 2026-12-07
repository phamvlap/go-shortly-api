package url

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestNewURL(t *testing.T) {
	userID := uuid.New()
	exp := time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)

	t.Run("with expiration", func(t *testing.T) {
		u, err := NewURL(userID, "abc1234", "https://example.com", &exp)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if u.ID == uuid.Nil || u.ID.Version() != 7 {
			t.Fatalf("expected UUIDv7 ID, got %v", u.ID)
		}
		if u.UserID != userID || u.ShortCode != "abc1234" || u.OriginalURL != "https://example.com" {
			t.Fatalf("unexpected URL fields: %+v", u)
		}
		if u.Status != StatusActive || u.IsDisabled() {
			t.Fatalf("expected active URL, got %q", u.Status)
		}
		if u.ExpiresAt == nil || !u.ExpiresAt.Equal(exp) {
			t.Fatalf("expected ExpiresAt=%v, got %v", exp, u.ExpiresAt)
		}
		if u.CreatedAt.IsZero() || !u.CreatedAt.Equal(u.UpdatedAt) || u.CreatedAt.Location() != time.UTC {
			t.Fatalf("unexpected timestamps: created=%v updated=%v", u.CreatedAt, u.UpdatedAt)
		}
	})

	t.Run("without expiration", func(t *testing.T) {
		u, err := NewURL(userID, "xyz9876", "https://example.org", nil)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if u.ExpiresAt != nil {
			t.Fatalf("expected nil ExpiresAt, got %v", u.ExpiresAt)
		}
	})
}

func TestURL_IsExpired(t *testing.T) {
	now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	past := now.Add(-time.Second)
	future := now.Add(time.Second)

	tests := []struct {
		name      string
		expiresAt *time.Time
		want      bool
	}{
		{name: "nil expiration", expiresAt: nil, want: false},
		{name: "future expiration", expiresAt: &future, want: false},
		{name: "exact boundary", expiresAt: &now, want: false},
		{name: "past expiration", expiresAt: &past, want: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			u := &URL{ExpiresAt: tc.expiresAt}
			if got := u.IsExpired(now); got != tc.want {
				t.Fatalf("IsExpired() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestURL_IsDisabled(t *testing.T) {
	tests := []struct {
		status Status
		want   bool
	}{
		{status: StatusActive, want: false},
		{status: StatusDisabled, want: true},
		{status: Status(""), want: false},
	}

	for _, tc := range tests {
		u := &URL{Status: tc.status}
		if got := u.IsDisabled(); got != tc.want {
			t.Fatalf("status=%q: IsDisabled() = %v, want %v", tc.status, got, tc.want)
		}
	}
}
