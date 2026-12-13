package queue

import (
	"time"

	"github.com/google/uuid"
)

const ClickBatchVersion1 = 1

type ClickBatchV1 struct {
	Version int           `json:"v"`
	Events  []ClickItemV1 `json:"e"`
}

// ClickItemV1 carries enriched click metadata over Asynq.
// Raw client IP addresses are never included in this payload.
type ClickItemV1 struct {
	EventID      uuid.UUID `json:"id"`
	URLID        uuid.UUID `json:"u"`
	OccurredAt   time.Time `json:"t"`
	UserAgent    string    `json:"ua"`
	ReferrerHost string    `json:"r,omitempty"`
	Country      string    `json:"c,omitempty"`
	VisitorHash  []byte    `json:"vh,omitempty"`
}
