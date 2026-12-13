package worker

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/hibiken/asynq"
	appanalytics "github.com/phamvlap/shortly-api/internal/application/analytics"
	"github.com/phamvlap/shortly-api/internal/infrastructure/queue"
)

type ClickHandler struct {
	recordBatchUseCase      *appanalytics.RecordClickBatchUseCase
	ensurePartitionsUseCase *appanalytics.EnsureClickPartitionsUseCase
}

func NewClickHandler(
	recordBatchUseCase *appanalytics.RecordClickBatchUseCase,
	ensurePartitionsUseCase *appanalytics.EnsureClickPartitionsUseCase,
) *ClickHandler {
	return &ClickHandler{
		recordBatchUseCase:      recordBatchUseCase,
		ensurePartitionsUseCase: ensurePartitionsUseCase,
	}
}

func (h *ClickHandler) HandleClickBatchTask(ctx context.Context, task *asynq.Task) error {
	var payload queue.ClickBatchV1
	if err := json.Unmarshal(task.Payload(), &payload); err != nil {
		return fmt.Errorf("unmarshal click batch payload: %w: %w", err, asynq.SkipRetry)
	}

	if payload.Version != queue.ClickBatchVersion1 {
		return fmt.Errorf("unsupported click batch version %d: %w", payload.Version, asynq.SkipRetry)
	}

	items := make([]appanalytics.ClickBatchItem, 0, len(payload.Events))
	for _, ev := range payload.Events {
		items = append(items, appanalytics.ClickBatchItem{
			EventID:      ev.EventID,
			URLID:        ev.URLID,
			OccurredAt:   ev.OccurredAt,
			UserAgent:    ev.UserAgent,
			ReferrerHost: ev.ReferrerHost,
			CountryCode:  ev.Country,
			VisitorHash:  ev.VisitorHash,
		})
	}

	return h.recordBatchUseCase.Execute(ctx, items)
}

func (h *ClickHandler) HandlePartitionEnsureTask(ctx context.Context, _ *asynq.Task) error {
	return h.ensurePartitionsUseCase.Execute(ctx, time.Now().UTC())
}
