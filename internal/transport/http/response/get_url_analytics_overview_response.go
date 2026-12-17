package response

import (
	"time"

	"github.com/google/uuid"
	"github.com/phamvlap/shortly-api/internal/domain/analytics"
)

type GetURLAnalyticsOverviewResponse struct {
	URLID                     uuid.UUID  `json:"url_id"`
	TotalClicks               int64      `json:"total_clicks"`
	FirstClickEventOccurredAt *time.Time `json:"first_click_event_occurred_at"`
	LastClickEventOccurredAt  *time.Time `json:"last_click_event_occurred_at"`
}

func ToGetURLAnalyticsOverviewResponse(overview *analytics.Overview) *GetURLAnalyticsOverviewResponse {
	if overview == nil {
		return nil
	}

	return &GetURLAnalyticsOverviewResponse{
		URLID:                     overview.URLID,
		TotalClicks:               overview.TotalClicks,
		FirstClickEventOccurredAt: overview.FirstClickEventOccurredAt,
		LastClickEventOccurredAt:  overview.LastClickEventOccurredAt,
	}
}
