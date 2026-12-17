//go:build integration

package repository

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/phamvlap/shortly-api/internal/domain/analytics"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestClickRepository_Integration(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set; skipping Postgres integration test")
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatalf("connect test postgres: %v", err)
	}

	repo := NewClickRepository(db)
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Microsecond)

	// 1. EnsurePartitions is idempotent.
	if err := repo.EnsurePartitions(ctx, now, 2); err != nil {
		t.Fatalf("first EnsurePartitions failed: %v", err)
	}
	if err := repo.EnsurePartitions(ctx, now, 2); err != nil {
		t.Fatalf("second EnsurePartitions failed: %v", err)
	}

	urlID := uuid.New()
	humanEventID, _ := uuid.NewV7()
	botEventID, _ := uuid.NewV7()
	visitorHash := []byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16}

	t.Cleanup(func() {
		db.Exec("DELETE FROM click_events WHERE url_id = ?", urlID)
	})

	batch := []analytics.ClickEvent{
		{
			EventID:      humanEventID,
			URLID:        urlID,
			OccurredAt:   now,
			ReferrerHost: "example.com",
			DeviceType:   analytics.DeviceTypeDesktop,
			Browser:      "Chrome",
			IsBot:        false,
			VisitorHash:  visitorHash,
		},
		{
			EventID:     botEventID,
			URLID:       urlID,
			OccurredAt:  now,
			DeviceType:  analytics.DeviceTypeBot,
			Browser:     analytics.BrowserUnknown,
			IsBot:       true,
			VisitorHash: visitorHash, // repo must store NULL
		},
	}

	// 2. Insert batch twice; second delivery must be a complete no-op.
	if err := repo.RecordBatch(ctx, batch); err != nil {
		t.Fatalf("first RecordBatch failed: %v", err)
	}
	if err := repo.RecordBatch(ctx, batch); err != nil {
		t.Fatalf("duplicate RecordBatch failed: %v", err)
	}

	var total int64
	if err := db.Raw("SELECT count(*) FROM click_events WHERE url_id = ?", urlID).Scan(&total).Error; err != nil {
		t.Fatalf("count query failed: %v", err)
	}
	if total != 2 {
		t.Fatalf("expected 2 rows after duplicate batch, got %d", total)
	}

	type row struct {
		IsBot        bool
		ReferrerHost *string
		CountryCode  *string
		VisitorHash  []byte
	}
	var botRow row
	if err := db.Raw(
		"SELECT is_bot, referrer_host, country_code, visitor_hash FROM click_events WHERE event_id = ? AND occurred_at = ?",
		botEventID, now,
	).Scan(&botRow).Error; err != nil {
		t.Fatalf("select bot row failed: %v", err)
	}
	if !botRow.IsBot || botRow.VisitorHash != nil || botRow.ReferrerHost != nil || botRow.CountryCode != nil {
		t.Fatalf("unexpected bot row: %+v", botRow)
	}
}

func TestClickRepository_GetOverview_Integration(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set; skipping Postgres integration test")
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatalf("connect test postgres: %v", err)
	}

	repo := NewClickRepository(db)
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Microsecond)

	if err := repo.EnsurePartitions(ctx, now, 1); err != nil {
		t.Fatalf("EnsurePartitions failed: %v", err)
	}

	targetURLID := uuid.New()
	otherURLID := uuid.New()
	t.Cleanup(func() {
		db.Exec("DELETE FROM click_events WHERE url_id IN (?, ?)", targetURLID, otherURLID)
	})

	// 1. Zero clicks -> total_clicks = 0, nil timestamps.
	overview, err := repo.GetOverview(ctx, targetURLID)
	if err != nil {
		t.Fatalf("GetOverview (empty) failed: %v", err)
	}
	if overview.TotalClicks != 0 || overview.FirstClickEventOccurredAt != nil || overview.LastClickEventOccurredAt != nil {
		t.Fatalf("expected zero overview, got %+v", overview)
	}

	// 2. Only bot clicks -> excluded from human overview.
	botEventID, _ := uuid.NewV7()
	botTime := now.Add(-2 * time.Minute)
	if err := repo.RecordBatch(ctx, []analytics.ClickEvent{
		analytics.NewClickEvent(botEventID, targetURLID, botTime, "", "", analytics.DeviceTypeBot, analytics.BrowserUnknown, true, nil),
	}); err != nil {
		t.Fatalf("RecordBatch (bot) failed: %v", err)
	}

	overview, err = repo.GetOverview(ctx, targetURLID)
	if err != nil {
		t.Fatalf("GetOverview (bot-only) failed: %v", err)
	}
	if overview.TotalClicks != 0 || overview.FirstClickEventOccurredAt != nil || overview.LastClickEventOccurredAt != nil {
		t.Fatalf("expected bot-only URL to have zero human clicks, got %+v", overview)
	}

	// 3. Mixed human + bot clicks across targetURLID and otherURLID.
	firstHuman := now.Add(-1 * time.Minute)
	lastHuman := now
	laterBot := now.Add(1 * time.Minute)
	ev1, _ := uuid.NewV7()
	ev2, _ := uuid.NewV7()
	ev3, _ := uuid.NewV7()
	evOther, _ := uuid.NewV7()
	hash := []byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16}

	if err := repo.RecordBatch(ctx, []analytics.ClickEvent{
		analytics.NewClickEvent(ev1, targetURLID, firstHuman, "example.com", "", analytics.DeviceTypeDesktop, "Chrome", false, hash),
		analytics.NewClickEvent(ev2, targetURLID, lastHuman, "example.com", "", analytics.DeviceTypeMobile, "Safari", false, hash),
		analytics.NewClickEvent(ev3, targetURLID, laterBot, "", "", analytics.DeviceTypeBot, analytics.BrowserUnknown, true, nil),
		analytics.NewClickEvent(evOther, otherURLID, now.Add(-5*time.Minute), "other.com", "", analytics.DeviceTypeDesktop, "Firefox", false, hash),
	}); err != nil {
		t.Fatalf("RecordBatch (mixed) failed: %v", err)
	}

	overview, err = repo.GetOverview(ctx, targetURLID)
	if err != nil {
		t.Fatalf("GetOverview (mixed) failed: %v", err)
	}
	if overview.URLID != targetURLID || overview.TotalClicks != 2 {
		t.Fatalf("expected 2 human clicks for %s, got %+v", targetURLID, overview)
	}
	if overview.FirstClickEventOccurredAt == nil || !overview.FirstClickEventOccurredAt.Equal(firstHuman) {
		t.Fatalf("expected first click %v, got %v", firstHuman, overview.FirstClickEventOccurredAt)
	}
	if overview.LastClickEventOccurredAt == nil || !overview.LastClickEventOccurredAt.Equal(lastHuman) {
		t.Fatalf("expected last click %v, got %v", lastHuman, overview.LastClickEventOccurredAt)
	}
}
