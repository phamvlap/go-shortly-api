package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/phamvlap/shortly-api/internal/application/ports"
	"github.com/phamvlap/shortly-api/internal/domain/analytics"
	"gorm.io/gorm"
)

const insertClickBatchSQL = `
INSERT INTO click_events (
	event_id,
	url_id,
	occurred_at,
	referrer_host,
	country_code,
	device_type,
	browser,
	is_bot,
	visitor_hash
)
SELECT * FROM unnest(
	$1::uuid[],
	$2::uuid[],
	$3::timestamptz[],
	$4::text[],
	$5::char(2)[],
	$6::text[],
	$7::text[],
	$8::boolean[],
	$9::bytea[]
)
ON CONFLICT (event_id, occurred_at) DO NOTHING
`

const selectOverviewSQL = `
SELECT
	COUNT(*)::bigint AS total_clicks,
	MIN(occurred_at) AS first_click_event_occurred_at,
	MAX(occurred_at) AS last_click_event_occurred_at
FROM click_events
WHERE url_id = $1
  AND NOT is_bot
`

type ClickRepository struct {
	db *gorm.DB
}

var _ ports.ClickRepository = (*ClickRepository)(nil)

func NewClickRepository(db *gorm.DB) *ClickRepository {
	return &ClickRepository{db: db}
}

type clickBatchParams struct {
	eventIDs      pgtype.FlatArray[pgtype.UUID]
	urlIDs        pgtype.FlatArray[pgtype.UUID]
	occurredAts   pgtype.FlatArray[pgtype.Timestamptz]
	referrerHosts pgtype.FlatArray[pgtype.Text]
	countryCodes  pgtype.FlatArray[pgtype.Text]
	deviceTypes   pgtype.FlatArray[string]
	browsers      pgtype.FlatArray[string]
	isBots        pgtype.FlatArray[bool]
	visitorHashes pgtype.FlatArray[[]byte]
}

func buildClickBatchParams(events []analytics.ClickEvent) clickBatchParams {
	n := len(events)
	params := clickBatchParams{
		eventIDs:      make(pgtype.FlatArray[pgtype.UUID], n),
		urlIDs:        make(pgtype.FlatArray[pgtype.UUID], n),
		occurredAts:   make(pgtype.FlatArray[pgtype.Timestamptz], n),
		referrerHosts: make(pgtype.FlatArray[pgtype.Text], n),
		countryCodes:  make(pgtype.FlatArray[pgtype.Text], n),
		deviceTypes:   make(pgtype.FlatArray[string], n),
		browsers:      make(pgtype.FlatArray[string], n),
		isBots:        make(pgtype.FlatArray[bool], n),
		visitorHashes: make(pgtype.FlatArray[[]byte], n),
	}

	for i, e := range events {
		params.eventIDs[i] = pgtype.UUID{Bytes: e.EventID, Valid: true}
		params.urlIDs[i] = pgtype.UUID{Bytes: e.URLID, Valid: true}
		params.occurredAts[i] = pgtype.Timestamptz{Time: e.OccurredAt.UTC(), Valid: true}
		params.referrerHosts[i] = pgtype.Text{String: e.ReferrerHost, Valid: e.ReferrerHost != ""}
		params.countryCodes[i] = pgtype.Text{String: e.CountryCode, Valid: e.CountryCode != ""}
		params.deviceTypes[i] = string(e.DeviceType)
		params.browsers[i] = e.Browser
		params.isBots[i] = e.IsBot

		if len(e.VisitorHash) > 0 {
			params.visitorHashes[i] = e.VisitorHash
		}
	}

	return params
}

func (r *ClickRepository) RecordBatch(ctx context.Context, events []analytics.ClickEvent) error {
	if len(events) == 0 {
		return nil
	}

	params := buildClickBatchParams(events)

	tx := dbFromContext(ctx, r.db).WithContext(ctx).Exec(
		insertClickBatchSQL,
		params.eventIDs,
		params.urlIDs,
		params.occurredAts,
		params.referrerHosts,
		params.countryCodes,
		params.deviceTypes,
		params.browsers,
		params.isBots,
		params.visitorHashes,
	)
	return tx.Error
}

type monthlyPartitionSpec struct {
	name  string
	start time.Time
	end   time.Time
}

func (s monthlyPartitionSpec) createSQL() string {
	return fmt.Sprintf(
		`CREATE TABLE IF NOT EXISTS "public"."%s" PARTITION OF "public"."click_events" FOR VALUES FROM ('%s') TO ('%s')`,
		s.name,
		s.start.Format(time.RFC3339),
		s.end.Format(time.RFC3339),
	)
}

func buildMonthlyPartitionSpecs(now time.Time, monthsAhead int) []monthlyPartitionSpec {
	if monthsAhead < 0 {
		monthsAhead = 0
	}

	utc := now.UTC()
	base := time.Date(utc.Year(), utc.Month(), 1, 0, 0, 0, 0, time.UTC)

	specs := make([]monthlyPartitionSpec, 0, monthsAhead+1)
	for i := 0; i <= monthsAhead; i++ {
		start := base.AddDate(0, i, 0)
		end := base.AddDate(0, i+1, 0)
		specs = append(specs, monthlyPartitionSpec{
			name:  fmt.Sprintf("click_events_%04d_%02d", start.Year(), start.Month()),
			start: start,
			end:   end,
		})
	}
	return specs
}

func (r *ClickRepository) EnsurePartitions(ctx context.Context, now time.Time, monthsAhead int) error {
	db := dbFromContext(ctx, r.db).WithContext(ctx)
	for _, spec := range buildMonthlyPartitionSpecs(now, monthsAhead) {
		if err := db.Exec(spec.createSQL()).Error; err != nil {
			return fmt.Errorf("ensure partition %s: %w", spec.name, err)
		}
	}
	return nil
}

type overviewRow struct {
	TotalClicks               int64      `gorm:"column:total_clicks"`
	FirstClickEventOccurredAt *time.Time `gorm:"column:first_click_event_occurred_at"`
	LastClickEventOccurredAt  *time.Time `gorm:"column:last_click_event_occurred_at"`
}

func (r *ClickRepository) GetOverview(ctx context.Context, urlID uuid.UUID) (*analytics.Overview, error) {
	var row overviewRow
	if err := dbFromContext(ctx, r.db).WithContext(ctx).Raw(selectOverviewSQL, urlID).Scan(&row).Error; err != nil {
		return nil, err
	}

	return analytics.NewOverview(
		urlID,
		row.TotalClicks,
		row.FirstClickEventOccurredAt,
		row.LastClickEventOccurredAt,
	), nil
}
