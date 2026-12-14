package analytics

import (
	"strings"
	"time"

	"github.com/google/uuid"
)

type DeviceType string

const (
	DeviceTypeDesktop DeviceType = "desktop"
	DeviceTypeMobile  DeviceType = "mobile"
	DeviceTypeTablet  DeviceType = "tablet"
	DeviceTypeBot     DeviceType = "bot"
	DeviceTypeUnknown DeviceType = "unknown"

	BrowserUnknown = "Unknown"
)

type ClickEvent struct {
	EventID      uuid.UUID
	URLID        uuid.UUID
	OccurredAt   time.Time
	ReferrerHost string
	CountryCode  string
	DeviceType   DeviceType
	Browser      string
	IsBot        bool
	VisitorHash  []byte
}

// NewClickEvent constructs a normalized ClickEvent, enforcing domain invariants
// (UTC timestamp, canonical DeviceType/Browser, and bot DeviceType/VisitorHash rules) in one place.
func NewClickEvent(
	eventID uuid.UUID,
	urlID uuid.UUID,
	occurredAt time.Time,
	referrerHost string,
	countryCode string,
	deviceType DeviceType,
	browser string,
	isBot bool,
	visitorHash []byte,
) ClickEvent {
	dt := NormalizeDeviceType(deviceType)
	b := NormalizeBrowser(browser)
	if isBot {
		dt = DeviceTypeBot
		visitorHash = nil
	}

	return ClickEvent{
		EventID:      eventID,
		URLID:        urlID,
		OccurredAt:   occurredAt.UTC(),
		ReferrerHost: referrerHost,
		CountryCode:  countryCode,
		DeviceType:   dt,
		Browser:      b,
		IsBot:        isBot,
		VisitorHash:  visitorHash,
	}
}

func NormalizeDeviceType(dt DeviceType) DeviceType {
	switch dt {
	case DeviceTypeDesktop, DeviceTypeMobile, DeviceTypeTablet, DeviceTypeBot, DeviceTypeUnknown:
		return dt
	}

	switch DeviceType(strings.ToLower(strings.TrimSpace(string(dt)))) {
	case DeviceTypeDesktop:
		return DeviceTypeDesktop
	case DeviceTypeMobile:
		return DeviceTypeMobile
	case DeviceTypeTablet:
		return DeviceTypeTablet
	case DeviceTypeBot:
		return DeviceTypeBot
	default:
		return DeviceTypeUnknown
	}
}

func NormalizeBrowser(browser string) string {
	trimmed := strings.TrimSpace(browser)
	if trimmed == "" {
		return BrowserUnknown
	}
	return trimmed
}
