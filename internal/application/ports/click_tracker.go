package ports

import (
	"time"

	"github.com/google/uuid"
)

type ClickEvent struct {
	UrlID     uuid.UUID
	ShortCode string
	IPAddress string
	UserAgent string
	Referer   string
	Timestamp time.Time
}

type ClickTracker interface {
	Track(event ClickEvent) error
}
