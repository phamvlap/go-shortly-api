package analytics

import (
	"context"
	"time"

	"github.com/phamvlap/shortly-api/internal/application/ports"
)

const DefaultPartitionMonthsAhead = 2

type EnsureClickPartitionsUseCase struct {
	clickRepo   ports.ClickRepository
	monthsAhead int
}

func NewEnsureClickPartitionsUseCase(clickRepo ports.ClickRepository, monthsAhead int) *EnsureClickPartitionsUseCase {
	if monthsAhead <= 0 {
		monthsAhead = DefaultPartitionMonthsAhead
	}
	return &EnsureClickPartitionsUseCase{
		clickRepo:   clickRepo,
		monthsAhead: monthsAhead,
	}
}

func (uc *EnsureClickPartitionsUseCase) Execute(ctx context.Context, now time.Time) error {
	return uc.clickRepo.EnsurePartitions(ctx, now.UTC(), uc.monthsAhead)
}
