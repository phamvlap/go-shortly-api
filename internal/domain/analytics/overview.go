package analytics

import (
	"time"

	"github.com/google/uuid"
)

type Overview struct {
	URLID                     uuid.UUID
	TotalClicks               int64
	FirstClickEventOccurredAt *time.Time
	LastClickEventOccurredAt  *time.Time
}

func NewOverview(
	urlID uuid.UUID,
	totalClicks int64,
	firstClickEventOccurredAt *time.Time,
	lastClickEventOccurredAt *time.Time,
) *Overview {
	return &Overview{
		URLID:                     urlID,
		TotalClicks:               totalClicks,
		FirstClickEventOccurredAt: toUTCPtr(firstClickEventOccurredAt),
		LastClickEventOccurredAt:  toUTCPtr(lastClickEventOccurredAt),
	}
}

func toUTCPtr(t *time.Time) *time.Time {
	if t == nil {
		return nil
	}
	utc := t.UTC()
	return &utc
}
