package ports

import (
	"context"
	"time"

	"github.com/phamvlap/shortly-api/internal/domain/analytics"
)

type ClickRepository interface {
	RecordBatch(ctx context.Context, events []analytics.ClickEvent) error
	EnsurePartitions(ctx context.Context, now time.Time, monthsAhead int) error
}
