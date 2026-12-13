package analytics

import "testing"

func TestIsBotUserAgent(t *testing.T) {
	bots := []struct {
		name string
		ua   string
	}{
		{"Googlebot", "Mozilla/5.0 (compatible; Googlebot/2.1; +http://www.google.com/bot.html)"},
		{"Bingbot", "Mozilla/5.0 (compatible; bingbot/2.0; +http://www.bing.com/bingbot.htm)"},
		{"Slackbot", "Slackbot-LinkExpanding 1.0 (+https://api.slack.com/robots)"},
		{"Facebook preview", "facebookexternalhit/1.1 (+http://www.facebook.com/externalhit_uatext.php)"},
		{"Twitterbot", "Twitterbot/1.0"},
		{"WhatsApp preview", "WhatsApp/2.23.20.0 A"},
		{"Discordbot", "Mozilla/5.0 (compatible; Discordbot/2.0; +https://discordapp.com)"},
		{"TelegramBot", "TelegramBot (like TwitterBot)"},
		{"LinkedInBot", "LinkedInBot/1.0 (compatible; Mozilla/5.0; Apache-HttpClient +http://www.linkedin.com)"},
		{"curl", "curl/8.4.0"},
		{"wget", "Wget/1.21.4"},
		{"Go HTTP client", "Go-http-client/2.0"},
		{"python-requests", "python-requests/2.31.0"},
		{"HeadlessChrome", "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) HeadlessChrome/120.0.0.0 Safari/537.36"},
		{"Custom hyphenated bot", "Acme-Bot/1.0 (+https://acme.example.com)"},
		{"Custom suffix bot", "my_custom_bot"},
	}

	for _, tc := range bots {
		t.Run("bot/"+tc.name, func(t *testing.T) {
			if !IsBotUserAgent(tc.ua) {
				t.Fatalf("expected bot for UA %q", tc.ua)
			}
		})
	}

	humans := []struct {
		name string
		ua   string
	}{
		{"empty", ""},
		{"whitespace", "   "},
		{"Chrome desktop", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36"},
		{"Safari iPhone", "Mozilla/5.0 (iPhone; CPU iPhone OS 18_1 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.1 Mobile/15E148 Safari/604.1"},
		{"Firefox Linux", "Mozilla/5.0 (X11; Ubuntu; Linux x86_64; rv:132.0) Gecko/20100101 Firefox/132.0"},
		{"Edge Windows", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36 Edg/131.0.0.0"},
		{"Cubot Android device", "Mozilla/5.0 (Linux; Android 13; CUBOT NOTE 40) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Mobile Safari/537.36"},
	}

	for _, tc := range humans {
		t.Run("human/"+tc.name, func(t *testing.T) {
			if IsBotUserAgent(tc.ua) {
				t.Fatalf("expected human (non-bot) for UA %q", tc.ua)
			}
		})
	}
}

func TestNormalizeHelpers(t *testing.T) {
	if got := NormalizeDeviceType(" MOBILE "); got != DeviceTypeMobile {
		t.Fatalf("got %q, want %q", got, DeviceTypeMobile)
	}
	if got := NormalizeDeviceType("smartwatch"); got != DeviceTypeUnknown {
		t.Fatalf("got %q, want %q", got, DeviceTypeUnknown)
	}
	if got := NormalizeBrowser("  "); got != BrowserUnknown {
		t.Fatalf("got %q, want %q", got, BrowserUnknown)
	}
	if got := NormalizeBrowser(" Chrome "); got != "Chrome" {
		t.Fatalf("got %q, want Chrome", got)
	}
}
