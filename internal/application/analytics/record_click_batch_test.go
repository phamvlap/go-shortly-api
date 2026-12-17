package analytics

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/phamvlap/shortly-api/internal/application/ports"
	domainanalytics "github.com/phamvlap/shortly-api/internal/domain/analytics"
)

type spyClickRepo struct {
	recorded       [][]domainanalytics.ClickEvent
	recordErr      error
	ensuredNow     time.Time
	ensuredMonths  int
	ensureErr      error
}

func (s *spyClickRepo) RecordBatch(_ context.Context, events []domainanalytics.ClickEvent) error {
	if s.recordErr != nil {
		return s.recordErr
	}
	s.recorded = append(s.recorded, events)
	return nil
}

func (s *spyClickRepo) EnsurePartitions(_ context.Context, now time.Time, monthsAhead int) error {
	s.ensuredNow = now
	s.ensuredMonths = monthsAhead
	return s.ensureErr
}

func (s *spyClickRepo) GetOverview(_ context.Context, urlID uuid.UUID) (*domainanalytics.Overview, error) {
	return domainanalytics.NewOverview(urlID, 0, nil, nil), nil
}

type stubUAParser struct {
	fn func(string) ports.ParsedUserAgent
}

func (s stubUAParser) Parse(ua string) ports.ParsedUserAgent {
	return s.fn(ua)
}

type spyMetrics struct {
	ports.NoopClickMetrics
	bots             int
	processObserved  int
}

func (m *spyMetrics) IncBot(n int)                           { m.bots += n }
func (m *spyMetrics) ObserveProcessDuration(time.Duration)   { m.processObserved++ }

func TestRecordClickBatchUseCase_Execute(t *testing.T) {
	t.Run("classifies humans and bots, nulls bot visitor_hash, and records metrics", func(t *testing.T) {
		repo := &spyClickRepo{}
		metrics := &spyMetrics{}
		parser := stubUAParser{fn: func(ua string) ports.ParsedUserAgent {
			if ua == "Chrome-Desktop" {
				return ports.ParsedUserAgent{
					DeviceType: domainanalytics.DeviceTypeDesktop,
					Browser:    "Chrome",
					IsBot:      false,
				}
			}
			return ports.ParsedUserAgent{
				DeviceType: domainanalytics.DeviceTypeUnknown,
				Browser:    "",
				IsBot:      false,
			}
		}}

		uc := NewRecordClickBatchUseCase(repo, parser, metrics)
		now := time.Now().UTC()
		hash := []byte("0123456789abcdef")

		err := uc.Execute(context.Background(), []ClickBatchItem{
			{
				EventID:      uuid.New(),
				URLID:        uuid.New(),
				OccurredAt:   now,
				UserAgent:    "Chrome-Desktop",
				ReferrerHost: "google.com",
				VisitorHash:  hash,
			},
			{
				EventID:     uuid.New(),
				URLID:       uuid.New(),
				OccurredAt:  now,
				UserAgent:   "Slackbot-LinkExpanding 1.0",
				VisitorHash: hash,
			},
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if len(repo.recorded) != 1 || len(repo.recorded[0]) != 2 {
			t.Fatalf("expected 1 batch of 2 events, got %+v", repo.recorded)
		}

		human := repo.recorded[0][0]
		if human.IsBot || human.DeviceType != domainanalytics.DeviceTypeDesktop || human.Browser != "Chrome" || len(human.VisitorHash) != 16 {
			t.Fatalf("unexpected human event: %+v", human)
		}

		bot := repo.recorded[0][1]
		if !bot.IsBot || bot.DeviceType != domainanalytics.DeviceTypeBot || bot.VisitorHash != nil || bot.Browser != domainanalytics.BrowserUnknown {
			t.Fatalf("unexpected bot event: %+v", bot)
		}

		if metrics.bots != 1 || metrics.processObserved != 1 {
			t.Fatalf("expected bots=1, processObserved=1; got %+v", metrics)
		}
	})

	t.Run("empty batch is a no-op", func(t *testing.T) {
		repo := &spyClickRepo{}
		uc := NewRecordClickBatchUseCase(repo, nil, nil)
		if err := uc.Execute(context.Background(), nil); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(repo.recorded) != 0 {
			t.Fatalf("expected no repo calls, got %d", len(repo.recorded))
		}
	})

	t.Run("propagates repository error without incrementing bot metric", func(t *testing.T) {
		dbErr := errors.New("connection refused")
		repo := &spyClickRepo{recordErr: dbErr}
		metrics := &spyMetrics{}
		uc := NewRecordClickBatchUseCase(repo, nil, metrics)

		err := uc.Execute(context.Background(), []ClickBatchItem{
			{EventID: uuid.New(), URLID: uuid.New(), OccurredAt: time.Now().UTC(), UserAgent: "Twitterbot/1.0"},
		})
		if !errors.Is(err, dbErr) {
			t.Fatalf("expected %v, got %v", dbErr, err)
		}
		if metrics.bots != 0 {
			t.Fatalf("expected bot metric not incremented on DB error, got %d", metrics.bots)
		}
	})
}

func TestEnsureClickPartitionsUseCase_Execute(t *testing.T) {
	repo := &spyClickRepo{}
	uc := NewEnsureClickPartitionsUseCase(repo, 0) // defaults to 2
	now := time.Date(2026, 12, 13, 10, 0, 0, 0, time.UTC)

	if err := uc.Execute(context.Background(), now); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if repo.ensuredMonths != DefaultPartitionMonthsAhead || !repo.ensuredNow.Equal(now) {
		t.Fatalf("unexpected EnsurePartitions call: now=%v months=%d", repo.ensuredNow, repo.ensuredMonths)
	}
}
