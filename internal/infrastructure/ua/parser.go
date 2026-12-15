package ua

import (
	"strings"

	"github.com/mileusna/useragent"
	"github.com/phamvlap/shortly-api/internal/application/ports"
	"github.com/phamvlap/shortly-api/internal/domain/analytics"
)

type Parser struct{}

var _ ports.UAParser = (*Parser)(nil)

func NewParser() *Parser {
	return &Parser{}
}

func (p *Parser) Parse(raw string) ports.ParsedUserAgent {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ports.ParsedUserAgent{
			DeviceType: analytics.DeviceTypeUnknown,
			Browser:    analytics.BrowserUnknown,
			IsBot:      false,
		}
	}

	parsed := useragent.Parse(trimmed)
	if parsed.Bot {
		return ports.ParsedUserAgent{
			DeviceType: analytics.DeviceTypeBot,
			Browser:    analytics.BrowserUnknown,
			IsBot:      true,
		}
	}

	return ports.ParsedUserAgent{
		DeviceType: mapDeviceType(parsed),
		Browser:    normalizeBrowser(parsed),
		IsBot:      false,
	}
}

func mapDeviceType(u useragent.UserAgent) analytics.DeviceType {
	switch {
	case u.Tablet, u.IsAndroid() && !strings.Contains(strings.ToLower(u.String), "mobile"):
		return analytics.DeviceTypeTablet
	case u.Mobile:
		return analytics.DeviceTypeMobile
	case u.Desktop:
		return analytics.DeviceTypeDesktop
	default:
		return analytics.DeviceTypeUnknown
	}
}

func normalizeBrowser(u useragent.UserAgent) string {
	switch u.Name {
	case useragent.Edge:
		return "Edge"
	case useragent.Opera, useragent.OperaMini, useragent.OperaTouch:
		return "Opera"
	case useragent.SamsungBrowser:
		return "Samsung Internet"
	case useragent.Firefox:
		return "Firefox"
	case useragent.Chrome:
		return "Chrome"
	case useragent.Safari, useragent.MobileSafari:
		return "Safari"
	case useragent.InternetExplorer, useragent.Msie:
		return "Internet Explorer"
	case "":
		return analytics.BrowserUnknown
	default:
		if strings.Contains(strings.ToLower(u.String), "ucbrowser/") {
			return "UC Browser"
		}
		return "Other"
	}
}
