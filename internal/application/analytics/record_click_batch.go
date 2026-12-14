package analytics

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/phamvlap/shortly-api/internal/application/ports"
	domainanalytics "github.com/phamvlap/shortly-api/internal/domain/analytics"
)

type ClickBatchItem struct {
	EventID      uuid.UUID
	URLID        uuid.UUID
	OccurredAt   time.Time
	UserAgent    string
	ReferrerHost string
	CountryCode  string
	VisitorHash  []byte
}

type RecordClickBatchUseCase struct {
	clickRepo ports.ClickRepository
	uaParser  ports.UAParser
	metrics   ports.ClickMetrics
}

func NewRecordClickBatchUseCase(
	clickRepo ports.ClickRepository,
	uaParser ports.UAParser,
	metrics ports.ClickMetrics,
) *RecordClickBatchUseCase {
	if metrics == nil {
		metrics = ports.NoopClickMetrics{}
	}
	return &RecordClickBatchUseCase{
		clickRepo: clickRepo,
		uaParser:  uaParser,
		metrics:   metrics,
	}
}

func (uc *RecordClickBatchUseCase) Execute(ctx context.Context, items []ClickBatchItem) error {
	if len(items) == 0 {
		return nil
	}

	start := time.Now()
	defer func() {
		uc.metrics.ObserveProcessDuration(time.Since(start))
	}()

	events := make([]domainanalytics.ClickEvent, 0, len(items))
	botCount := 0

	for _, item := range items {
		var parsed ports.ParsedUserAgent
		if uc.uaParser != nil {
			parsed = uc.uaParser.Parse(item.UserAgent)
		}

		isBot := parsed.IsBot || domainanalytics.IsBotUserAgent(item.UserAgent)
		if isBot {
			botCount++
		}

		events = append(events, domainanalytics.NewClickEvent(
			item.EventID,
			item.URLID,
			item.OccurredAt,
			item.ReferrerHost,
			item.CountryCode,
			parsed.DeviceType,
			parsed.Browser,
			isBot,
			item.VisitorHash,
		))
	}

	if err := uc.clickRepo.RecordBatch(ctx, events); err != nil {
		return err
	}

	if botCount > 0 {
		uc.metrics.IncBot(botCount)
	}

	return nil
}
