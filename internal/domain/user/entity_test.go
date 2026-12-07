package user

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestNewUser(t *testing.T) {
	u, err := NewUser("alice@example.com", "alice123", "hashed-password")
	if err != nil {
		t.Fatalf("unexpected error creating user: %v", err)
	}
	if u.ID == uuid.Nil {
		t.Fatal("expected non-nil user ID")
	}
	if u.ID.Version() != 7 {
		t.Fatalf("expected UUIDv7, got version %d", u.ID.Version())
	}
	if u.Email != "alice@example.com" {
		t.Fatalf("expected email alice@example.com, got %q", u.Email)
	}
	if u.Username != "alice123" {
		t.Fatalf("expected username alice123, got %q", u.Username)
	}
	if u.Password != "hashed-password" {
		t.Fatalf("expected password hashed-password, got %q", u.Password)
	}
	if u.IsSuperUser {
		t.Fatal("expected IsSuperUser to default to false")
	}
	if u.EmailVerifiedAt != nil || u.IsEmailVerified() {
		t.Fatal("expected new user email to be unverified")
	}
	if u.Status != StatusActive || u.IsSuspended() {
		t.Fatalf("expected new user status active, got %q", u.Status)
	}
	if u.SuspendedAt != nil {
		t.Fatalf("expected SuspendedAt to be nil, got %v", u.SuspendedAt)
	}
	if u.CreatedAt.IsZero() || !u.CreatedAt.Equal(u.UpdatedAt) {
		t.Fatalf("expected equal non-zero CreatedAt/UpdatedAt, got %v / %v", u.CreatedAt, u.UpdatedAt)
	}
	if u.CreatedAt.Location() != time.UTC {
		t.Fatalf("expected UTC timestamps, got %v", u.CreatedAt.Location())
	}
}

func TestUser_JSONOmitsPassword(t *testing.T) {
	u, err := NewUser("alice@example.com", "alice123", "$2a$10$secretbcryptvalue")
	if err != nil {
		t.Fatalf("unexpected error creating user: %v", err)
	}

	raw, err := json.Marshal(u)
	if err != nil {
		t.Fatalf("unexpected error marshaling user: %v", err)
	}

	if strings.Contains(string(raw), "secretbcryptvalue") || strings.Contains(string(raw), `"password"`) {
		t.Fatalf("expected password to be omitted from JSON, got: %s", string(raw))
	}
}

func TestUser_IsEmailVerified(t *testing.T) {
	u := &User{}
	if u.IsEmailVerified() {
		t.Fatal("expected false when EmailVerifiedAt is nil")
	}
	now := time.Now().UTC()
	u.EmailVerifiedAt = &now
	if !u.IsEmailVerified() {
		t.Fatal("expected true when EmailVerifiedAt is set")
	}
}

func TestUser_SuspendAndActivate(t *testing.T) {
	u, err := NewUser("alice@example.com", "alice123", "hash")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	suspendAt := time.Date(2026, 6, 1, 10, 0, 0, 0, time.UTC)
	u.Suspend(suspendAt)
	if !u.IsSuspended() || u.Status != StatusSuspended {
		t.Fatalf("expected suspended user, got status=%q", u.Status)
	}
	if u.SuspendedAt == nil || !u.SuspendedAt.Equal(suspendAt) {
		t.Fatalf("expected SuspendedAt=%v, got %v", suspendAt, u.SuspendedAt)
	}
	if !u.UpdatedAt.Equal(suspendAt) {
		t.Fatalf("expected UpdatedAt=%v, got %v", suspendAt, u.UpdatedAt)
	}

	activateAt := suspendAt.Add(2 * time.Hour)
	u.Activate(activateAt)
	if u.IsSuspended() || u.Status != StatusActive {
		t.Fatalf("expected active user, got status=%q", u.Status)
	}
	if u.SuspendedAt != nil {
		t.Fatalf("expected SuspendedAt=nil after activate, got %v", u.SuspendedAt)
	}
	if !u.UpdatedAt.Equal(activateAt) {
		t.Fatalf("expected UpdatedAt=%v, got %v", activateAt, u.UpdatedAt)
	}
}
