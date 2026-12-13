package ua

import (
	"strings"

	"github.com/phamvlap/shortly-api/internal/application/ports"
	"github.com/phamvlap/shortly-api/internal/domain/analytics"
)

type Parser struct{}

var _ ports.UAParser = (*Parser)(nil)

func NewParser() *Parser {
	return &Parser{}
}

func (p *Parser) Parse(userAgent string) ports.ParsedUserAgent {
	trimmed := strings.TrimSpace(userAgent)
	if trimmed == "" {
		return ports.ParsedUserAgent{
			DeviceType: analytics.DeviceTypeUnknown,
			Browser:    analytics.BrowserUnknown,
			IsBot:      false,
		}
	}

	if analytics.IsBotUserAgent(trimmed) {
		return ports.ParsedUserAgent{
			DeviceType: analytics.DeviceTypeBot,
			Browser:    analytics.BrowserUnknown,
			IsBot:      true,
		}
	}

	lower := strings.ToLower(trimmed)

	return ports.ParsedUserAgent{
		DeviceType: detectDeviceType(lower),
		Browser:    detectBrowser(lower),
		IsBot:      false,
	}
}

func detectBrowser(lower string) string {
	switch {
	case strings.Contains(lower, "edg/") || strings.Contains(lower, "edga/") || strings.Contains(lower, "edgios/") || strings.Contains(lower, "edge/"):
		return "Edge"
	case strings.Contains(lower, "opr/") || strings.Contains(lower, "opera"):
		return "Opera"
	case strings.Contains(lower, "samsungbrowser/"):
		return "Samsung Internet"
	case strings.Contains(lower, "ucbrowser/"):
		return "UC Browser"
	case strings.Contains(lower, "firefox/") || strings.Contains(lower, "fxios/"):
		return "Firefox"
	case strings.Contains(lower, "chrome/") || strings.Contains(lower, "crios/") || strings.Contains(lower, "chromium/"):
		return "Chrome"
	case strings.Contains(lower, "safari/"):
		return "Safari"
	case strings.Contains(lower, "msie ") || strings.Contains(lower, "trident/"):
		return "Internet Explorer"
	default:
		return "Other"
	}
}

func detectDeviceType(lower string) analytics.DeviceType {
	switch {
	case strings.Contains(lower, "ipad") ||
		strings.Contains(lower, "tablet") ||
		strings.Contains(lower, "playbook") ||
		strings.Contains(lower, "kindle") ||
		strings.Contains(lower, "silk/") ||
		(strings.Contains(lower, "android") && !strings.Contains(lower, "mobile")):
		return analytics.DeviceTypeTablet
	case strings.Contains(lower, "iphone") ||
		strings.Contains(lower, "ipod") ||
		strings.Contains(lower, "mobile") ||
		strings.Contains(lower, "windows phone") ||
		strings.Contains(lower, "blackberry") ||
		strings.Contains(lower, "opera mini") ||
		strings.Contains(lower, "android"):
		return analytics.DeviceTypeMobile
	case strings.Contains(lower, "windows") ||
		strings.Contains(lower, "macintosh") ||
		strings.Contains(lower, "mac os x") ||
		strings.Contains(lower, "x11") ||
		strings.Contains(lower, "linux") ||
		strings.Contains(lower, "cros"):
		return analytics.DeviceTypeDesktop
	default:
		return analytics.DeviceTypeUnknown
	}
}
