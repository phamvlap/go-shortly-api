package tag

import (
	"testing"

	"github.com/google/uuid"
)

func TestNewTag(t *testing.T) {
	userID := uuid.New()

	entity, err := NewTag(userID, "marketing")
	if err != nil {
		t.Fatalf("NewTag failed: %v", err)
	}
	if entity.ID == uuid.Nil {
		t.Fatal("expected non-nil UUID")
	}
	if entity.UserID != userID {
		t.Fatalf("expected userID %s, got %s", userID, entity.UserID)
	}
	if entity.Name != "marketing" {
		t.Fatalf("expected name %q, got %q", "marketing", entity.Name)
	}
	if entity.CreatedAt.IsZero() || entity.UpdatedAt.IsZero() {
		t.Fatal("expected non-zero timestamps")
	}
}
