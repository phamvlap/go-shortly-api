package refresh_token

import (
	"bytes"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestNewRefreshToken(t *testing.T) {
	userID := uuid.New()
	familyID := uuid.New()
	hash := []byte("sha256-token-hash")
	exp := time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC)

	rt, err := NewRefreshToken(userID, familyID, hash, exp)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rt.ID == uuid.Nil || rt.ID.Version() != 7 {
		t.Fatalf("expected UUIDv7 ID, got %v", rt.ID)
	}
	if rt.UserID != userID || rt.FamilyID != familyID {
		t.Fatalf("unexpected IDs: user=%v family=%v", rt.UserID, rt.FamilyID)
	}
	if !bytes.Equal(rt.TokenHash, hash) {
		t.Fatalf("expected hash %x, got %x", hash, rt.TokenHash)
	}
	if !rt.ExpiresAt.Equal(exp) {
		t.Fatalf("expected ExpiresAt=%v, got %v", exp, rt.ExpiresAt)
	}
	if rt.RevokedAt != nil || rt.IsRevoked() {
		t.Fatal("expected new token to not be revoked")
	}
	if rt.CreatedAt.IsZero() || !rt.CreatedAt.Equal(rt.UpdatedAt) || rt.CreatedAt.Location() != time.UTC {
		t.Fatalf("unexpected timestamps: created=%v updated=%v", rt.CreatedAt, rt.UpdatedAt)
	}
}

func TestRefreshToken_IsExpired(t *testing.T) {
	now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	tests := []struct {
		name      string
		expiresAt time.Time
		want      bool
	}{
		{name: "before expiry", expiresAt: now.Add(time.Second), want: false},
		{name: "at exact expiry", expiresAt: now, want: false},
		{name: "after expiry", expiresAt: now.Add(-time.Second), want: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rt := &RefreshToken{ExpiresAt: tc.expiresAt}
			if got := rt.IsExpired(now); got != tc.want {
				t.Fatalf("IsExpired() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestRefreshToken_IsRevoked(t *testing.T) {
	rt := &RefreshToken{}
	if rt.IsRevoked() {
		t.Fatal("expected false when RevokedAt is nil")
	}
	now := time.Now().UTC()
	rt.RevokedAt = &now
	if !rt.IsRevoked() {
		t.Fatal("expected true when RevokedAt is set")
	}
}
