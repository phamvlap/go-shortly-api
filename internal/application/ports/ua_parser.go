package ports

import "github.com/phamvlap/shortly-api/internal/domain/analytics"

type ParsedUserAgent struct {
	DeviceType analytics.DeviceType
	Browser    string
	IsBot      bool
}

type UAParser interface {
	Parse(userAgent string) ParsedUserAgent
}
