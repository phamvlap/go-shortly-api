package worker

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/hibiken/asynq"
	appanalytics "github.com/phamvlap/shortly-api/internal/application/analytics"
	domainanalytics "github.com/phamvlap/shortly-api/internal/domain/analytics"
	"github.com/phamvlap/shortly-api/internal/infrastructure/queue"
	"github.com/phamvlap/shortly-api/internal/infrastructure/ua"
)

type spyClickRepository struct {
	recorded      [][]domainanalytics.ClickEvent
	recordErr     error
	ensureCalled  bool
	ensureErr     error
}

func (s *spyClickRepository) RecordBatch(_ context.Context, events []domainanalytics.ClickEvent) error {
	if s.recordErr != nil {
		return s.recordErr
	}
	s.recorded = append(s.recorded, events)
	return nil
}

func (s *spyClickRepository) EnsurePartitions(_ context.Context, _ time.Time, _ int) error {
	s.ensureCalled = true
	return s.ensureErr
}

func (s *spyClickRepository) GetOverview(_ context.Context, urlID uuid.UUID) (*domainanalytics.Overview, error) {
	return domainanalytics.NewOverview(urlID, 0, nil, nil), nil
}

func TestClickHandler_HandleClickBatchTask(t *testing.T) {
	t.Run("processes valid v1 payload", func(t *testing.T) {
		repo := &spyClickRepository{}
		h := NewClickHandler(
			appanalytics.NewRecordClickBatchUseCase(repo, ua.NewParser(), nil),
			appanalytics.NewEnsureClickPartitionsUseCase(repo, 2),
		)

		eventID := uuid.New()
		urlID := uuid.New()
		raw, err := json.Marshal(queue.ClickBatchV1{
			Version: queue.ClickBatchVersion1,
			Events: []queue.ClickItemV1{
				{
					EventID:      eventID,
					URLID:        urlID,
					OccurredAt:   time.Now().UTC(),
					UserAgent:    "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) Chrome/131.0.0.0 Safari/537.36",
					ReferrerHost: "example.com",
					VisitorHash:  []byte("0123456789abcdef"),
				},
			},
		})
		if err != nil {
			t.Fatalf("marshal failed: %v", err)
		}

		task := asynq.NewTask(queue.TypeClickBatch, raw)
		if err := h.HandleClickBatchTask(context.Background(), task); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(repo.recorded) != 1 || len(repo.recorded[0]) != 1 || repo.recorded[0][0].EventID != eventID {
			t.Fatalf("unexpected recorded events: %+v", repo.recorded)
		}
	})

	t.Run("returns SkipRetry on invalid JSON", func(t *testing.T) {
		repo := &spyClickRepository{}
		h := NewClickHandler(
			appanalytics.NewRecordClickBatchUseCase(repo, ua.NewParser(), nil),
			appanalytics.NewEnsureClickPartitionsUseCase(repo, 2),
		)

		task := asynq.NewTask(queue.TypeClickBatch, []byte("{bad-json"))
		err := h.HandleClickBatchTask(context.Background(), task)
		if !errors.Is(err, asynq.SkipRetry) {
			t.Fatalf("expected asynq.SkipRetry, got %v", err)
		}
		if len(repo.recorded) != 0 {
			t.Fatal("expected repo not called on bad JSON")
		}
	})

	t.Run("returns SkipRetry on unknown payload version", func(t *testing.T) {
		repo := &spyClickRepository{}
		h := NewClickHandler(
			appanalytics.NewRecordClickBatchUseCase(repo, ua.NewParser(), nil),
			appanalytics.NewEnsureClickPartitionsUseCase(repo, 2),
		)

		raw, _ := json.Marshal(queue.ClickBatchV1{Version: 99})
		task := asynq.NewTask(queue.TypeClickBatch, raw)
		err := h.HandleClickBatchTask(context.Background(), task)
		if !errors.Is(err, asynq.SkipRetry) {
			t.Fatalf("expected asynq.SkipRetry for version 99, got %v", err)
		}
	})

	t.Run("propagates transient DB error without SkipRetry", func(t *testing.T) {
		dbErr := errors.New("postgres timeout")
		repo := &spyClickRepository{recordErr: dbErr}
		h := NewClickHandler(
			appanalytics.NewRecordClickBatchUseCase(repo, ua.NewParser(), nil),
			appanalytics.NewEnsureClickPartitionsUseCase(repo, 2),
		)

		raw, _ := json.Marshal(queue.ClickBatchV1{
			Version: queue.ClickBatchVersion1,
			Events: []queue.ClickItemV1{
				{EventID: uuid.New(), URLID: uuid.New(), OccurredAt: time.Now().UTC()},
			},
		})
		task := asynq.NewTask(queue.TypeClickBatch, raw)
		err := h.HandleClickBatchTask(context.Background(), task)
		if !errors.Is(err, dbErr) {
			t.Fatalf("expected %v, got %v", dbErr, err)
		}
		if errors.Is(err, asynq.SkipRetry) {
			t.Fatal("transient DB error must NOT be wrapped with asynq.SkipRetry")
		}
	})
}

func TestClickHandler_HandlePartitionEnsureTask(t *testing.T) {
	repo := &spyClickRepository{}
	h := NewClickHandler(
		appanalytics.NewRecordClickBatchUseCase(repo, ua.NewParser(), nil),
		appanalytics.NewEnsureClickPartitionsUseCase(repo, 2),
	)

	task := asynq.NewTask(queue.TypePartitionEnsure, nil)
	if err := h.HandlePartitionEnsureTask(context.Background(), task); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !repo.ensureCalled {
		t.Fatal("expected EnsurePartitions to be called")
	}
}
