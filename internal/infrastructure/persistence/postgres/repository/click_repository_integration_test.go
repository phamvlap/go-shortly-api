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
