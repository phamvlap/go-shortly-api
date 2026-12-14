package analytics

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestNewClickEvent_NormalizesHumanEvent(t *testing.T) {
	loc := time.FixedZone("UTC+7", 7*3600)
	occurredAt := time.Date(2026, 12, 13, 22, 0, 0, 0, loc) // 15:00 UTC
	eventID := uuid.New()
	urlID := uuid.New()
	hash := []byte{1, 2, 3, 4}

	ev := NewClickEvent(
		eventID,
		urlID,
		occurredAt,
		"google.com",
		"VN",
		DeviceType("  MOBILE "),
		"  Chrome ",
		false,
		hash,
	)

	if ev.EventID != eventID || ev.URLID != urlID {
		t.Fatalf("unexpected IDs: %+v", ev)
	}
	if ev.OccurredAt.Location() != time.UTC || ev.OccurredAt.Hour() != 15 {
		t.Fatalf("expected UTC 15:00, got %v", ev.OccurredAt)
	}
	if ev.DeviceType != DeviceTypeMobile {
		t.Fatalf("expected %q, got %q", DeviceTypeMobile, ev.DeviceType)
	}
	if ev.Browser != "Chrome" {
		t.Fatalf("expected %q, got %q", "Chrome", ev.Browser)
	}
	if ev.IsBot {
		t.Fatalf("expected IsBot=false")
	}
	if len(ev.VisitorHash) != len(hash) {
		t.Fatalf("expected visitor hash preserved, got %x", ev.VisitorHash)
	}
}

func TestNewClickEvent_EnforcesBotInvariantsAndDefaults(t *testing.T) {
	ev := NewClickEvent(
		uuid.New(),
		uuid.New(),
		time.Now(),
		"",
		"",
		DeviceTypeDesktop,
		"   ",
		true,
		[]byte{1, 2, 3, 4},
	)

	if ev.DeviceType != DeviceTypeBot {
		t.Fatalf("expected %q for bot, got %q", DeviceTypeBot, ev.DeviceType)
	}
	if ev.Browser != BrowserUnknown {
		t.Fatalf("expected %q for blank browser, got %q", BrowserUnknown, ev.Browser)
	}
	if !ev.IsBot {
		t.Fatalf("expected IsBot=true")
	}
	if ev.VisitorHash != nil {
		t.Fatalf("expected nil visitor hash for bot, got %x", ev.VisitorHash)
	}
}
