package ports

import (
	"time"

	"github.com/google/uuid"
)

type RawClick struct {
	EventID    uuid.UUID
	URLID      uuid.UUID
	ShortCode  string
	IPAddress  string
	UserAgent  string
	Referer    string
	OccurredAt time.Time
}

type ClickTracker interface {
	Track(event RawClick) // never blocks, never errors
}
