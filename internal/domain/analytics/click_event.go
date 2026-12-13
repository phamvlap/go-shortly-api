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

func NormalizeDeviceType(dt DeviceType) DeviceType {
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
