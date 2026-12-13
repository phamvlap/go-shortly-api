package repository

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/phamvlap/shortly-api/internal/domain/analytics"
)

func TestBuildClickBatchParams(t *testing.T) {
	loc := time.FixedZone("UTC+7", 7*3600)
	t1 := time.Date(2026, 12, 13, 22, 0, 0, 0, loc) // 15:00 UTC
	t2 := time.Date(2026, 12, 13, 22, 5, 0, 0, loc)

	humanID := uuid.New()
	botID := uuid.New()
	urlID := uuid.New()
	hash := []byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16}

	params := buildClickBatchParams([]analytics.ClickEvent{
		{
			EventID:      humanID,
			URLID:        urlID,
			OccurredAt:   t1,
			ReferrerHost: "google.com",
			CountryCode:  "",
			DeviceType:   analytics.DeviceTypeDesktop,
			Browser:      "Chrome",
			IsBot:        false,
			VisitorHash:  hash,
		},
		{
			EventID:      botID,
			URLID:        urlID,
			OccurredAt:   t2,
			ReferrerHost: "",
			CountryCode:  "",
			DeviceType:   analytics.DeviceTypeBot,
			Browser:      "",
			IsBot:        true,
			VisitorHash:  hash, // must be forced nil for bots
		},
	})

	if len(params.eventIDs) != 2 {
		t.Fatalf("expected 2 items, got %d", len(params.eventIDs))
	}
	if params.eventIDs[0].Bytes != humanID || !params.eventIDs[0].Valid {
		t.Fatalf("unexpected human eventID: %+v", params.eventIDs[0])
	}
	if params.occurredAts[0].Time.Location() != time.UTC || params.occurredAts[0].Time.Hour() != 15 {
		t.Fatalf("expected UTC 15:00, got %v", params.occurredAts[0].Time)
	}
	if !params.referrerHosts[0].Valid || params.referrerHosts[0].String != "google.com" {
		t.Fatalf("unexpected human referrer: %+v", params.referrerHosts[0])
	}
	if params.referrerHosts[1].Valid {
		t.Fatalf("expected NULL referrer for empty string, got %+v", params.referrerHosts[1])
	}
	if params.countryCodes[0].Valid || params.countryCodes[1].Valid {
		t.Fatalf("expected NULL country codes in Phase 1")
	}
	if params.browsers[1] != analytics.BrowserUnknown {
		t.Fatalf("expected %q for empty browser, got %q", analytics.BrowserUnknown, params.browsers[1])
	}
	if len(params.visitorHashes[0]) != 16 {
		t.Fatalf("expected 16-byte visitor hash for human, got %d", len(params.visitorHashes[0]))
	}
	if params.visitorHashes[1] != nil {
		t.Fatalf("expected nil visitor hash for bot, got %x", params.visitorHashes[1])
	}

	// Verify pgx/v5 pgtype.Map encodes all 9 unnest array arguments cleanly.
	m := pgtype.NewMap()
	checks := []struct {
		name string
		oid  uint32
		val  any
	}{
		{"uuid[]", pgtype.UUIDArrayOID, params.eventIDs},
		{"url uuid[]", pgtype.UUIDArrayOID, params.urlIDs},
		{"timestamptz[]", pgtype.TimestamptzArrayOID, params.occurredAts},
		{"referrer text[]", pgtype.TextArrayOID, params.referrerHosts},
		{"country text[]", pgtype.TextArrayOID, params.countryCodes},
		{"device text[]", pgtype.TextArrayOID, params.deviceTypes},
		{"browser text[]", pgtype.TextArrayOID, params.browsers},
		{"is_bot bool[]", pgtype.BoolArrayOID, params.isBots},
		{"visitor_hash bytea[]", pgtype.ByteaArrayOID, params.visitorHashes},
	}
	for _, tc := range checks {
		buf, err := m.Encode(tc.oid, pgtype.TextFormatCode, tc.val, nil)
		if err != nil {
			t.Fatalf("pgx failed to encode %s: %v", tc.name, err)
		}
		if len(buf) == 0 {
			t.Fatalf("pgx encoded empty buffer for %s", tc.name)
		}
	}
}

func TestClickRepository_RecordBatch_EmptyIsNoop(t *testing.T) {
	repo := NewClickRepository(nil)
	if err := repo.RecordBatch(context.Background(), nil); err != nil {
		t.Fatalf("expected nil error for empty batch, got %v", err)
	}
	if err := repo.RecordBatch(context.Background(), []analytics.ClickEvent{}); err != nil {
		t.Fatalf("expected nil error for empty slice, got %v", err)
	}
}

func TestBuildMonthlyPartitionSpecs(t *testing.T) {
	// Year boundary: December -> January -> February
	now := time.Date(2026, 12, 31, 23, 59, 59, 0, time.UTC)
	specs := buildMonthlyPartitionSpecs(now, 2)

	if len(specs) != 3 {
		t.Fatalf("expected 3 specs, got %d", len(specs))
	}

	want := []struct {
		name string
		sql  string
	}{
		{
			name: "click_events_2026_12",
			sql:  `CREATE TABLE IF NOT EXISTS "public"."click_events_2026_12" PARTITION OF "public"."click_events" FOR VALUES FROM ('2026-12-01T00:00:00Z') TO ('2027-01-01T00:00:00Z')`,
		},
		{
			name: "click_events_2027_01",
			sql:  `CREATE TABLE IF NOT EXISTS "public"."click_events_2027_01" PARTITION OF "public"."click_events" FOR VALUES FROM ('2027-01-01T00:00:00Z') TO ('2027-02-01T00:00:00Z')`,
		},
		{
			name: "click_events_2027_02",
			sql:  `CREATE TABLE IF NOT EXISTS "public"."click_events_2027_02" PARTITION OF "public"."click_events" FOR VALUES FROM ('2027-02-01T00:00:00Z') TO ('2027-03-01T00:00:00Z')`,
		},
	}

	for i, tc := range want {
		if specs[i].name != tc.name {
			t.Fatalf("spec[%d].name = %q, want %q", i, specs[i].name, tc.name)
		}
		if gotSQL := specs[i].createSQL(); gotSQL != tc.sql {
			t.Fatalf("spec[%d].createSQL() =\n  %s\nwant:\n  %s", i, gotSQL, tc.sql)
		}
	}

	// Negative monthsAhead clamps to 0 (current month only).
	single := buildMonthlyPartitionSpecs(now, -3)
	if len(single) != 1 || single[0].name != "click_events_2026_12" {
		t.Fatalf("unexpected specs for negative monthsAhead: %+v", single)
	}
}
