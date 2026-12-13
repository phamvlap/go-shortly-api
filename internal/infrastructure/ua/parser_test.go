package ua

import (
	"testing"

	"github.com/phamvlap/shortly-api/internal/domain/analytics"
)

func TestParser_Parse(t *testing.T) {
	p := NewParser()

	tests := []struct {
		name       string
		ua         string
		wantDevice analytics.DeviceType
		wantBrows  string
		wantBot    bool
	}{
		{
			name:       "empty",
			ua:         "",
			wantDevice: analytics.DeviceTypeUnknown,
			wantBrows:  analytics.BrowserUnknown,
			wantBot:    false,
		},
		{
			name:       "Chrome desktop macOS",
			ua:         "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36",
			wantDevice: analytics.DeviceTypeDesktop,
			wantBrows:  "Chrome",
			wantBot:    false,
		},
		{
			name:       "Edge Windows",
			ua:         "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36 Edg/131.0.0.0",
			wantDevice: analytics.DeviceTypeDesktop,
			wantBrows:  "Edge",
			wantBot:    false,
		},
		{
			name:       "Safari iPhone",
			ua:         "Mozilla/5.0 (iPhone; CPU iPhone OS 18_1 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.1 Mobile/15E148 Safari/604.1",
			wantDevice: analytics.DeviceTypeMobile,
			wantBrows:  "Safari",
			wantBot:    false,
		},
		{
			name:       "Safari iPad",
			ua:         "Mozilla/5.0 (iPad; CPU OS 17_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.0 Mobile/15E148 Safari/604.1",
			wantDevice: analytics.DeviceTypeTablet,
			wantBrows:  "Safari",
			wantBot:    false,
		},
		{
			name:       "Android tablet without Mobile token",
			ua:         "Mozilla/5.0 (Linux; Android 13; SM-X700) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36",
			wantDevice: analytics.DeviceTypeTablet,
			wantBrows:  "Chrome",
			wantBot:    false,
		},
		{
			name:       "Firefox Linux",
			ua:         "Mozilla/5.0 (X11; Ubuntu; Linux x86_64; rv:132.0) Gecko/20100101 Firefox/132.0",
			wantDevice: analytics.DeviceTypeDesktop,
			wantBrows:  "Firefox",
			wantBot:    false,
		},
		{
			name:       "Samsung Internet mobile",
			ua:         "Mozilla/5.0 (Linux; Android 14; SM-S918B) AppleWebKit/537.36 (KHTML, like Gecko) SamsungBrowser/25.0 Chrome/121.0.0.0 Mobile Safari/537.36",
			wantDevice: analytics.DeviceTypeMobile,
			wantBrows:  "Samsung Internet",
			wantBot:    false,
		},
		{
			name:       "Slackbot previewer",
			ua:         "Slackbot-LinkExpanding 1.0 (+https://api.slack.com/robots)",
			wantDevice: analytics.DeviceTypeBot,
			wantBrows:  analytics.BrowserUnknown,
			wantBot:    true,
		},
		{
			name:       "Googlebot",
			ua:         "Mozilla/5.0 (compatible; Googlebot/2.1; +http://www.google.com/bot.html)",
			wantDevice: analytics.DeviceTypeBot,
			wantBrows:  analytics.BrowserUnknown,
			wantBot:    true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := p.Parse(tc.ua)
			if got.DeviceType != tc.wantDevice || got.Browser != tc.wantBrows || got.IsBot != tc.wantBot {
				t.Fatalf("Parse(%q) = %+v, want (device=%q, browser=%q, isBot=%v)",
					tc.ua, got, tc.wantDevice, tc.wantBrows, tc.wantBot)
			}
		})
	}
}
