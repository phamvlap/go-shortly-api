package analytics

import "strings"

// knownBotSubstrings covers search/SEO crawlers, chat/social link previewers,
// headless automation, CLI HTTP clients, and uptime monitors.
var knownBotSubstrings = []string{
	// Search & AI crawlers
	"googlebot",
	"bingbot",
	"baiduspider",
	"yandexbot",
	"duckduckbot",
	"slurp",
	"applebot",
	"ahrefsbot",
	"semrushbot",
	"mj12bot",
	"dotbot",
	"petalbot",
	"bytespider",
	"gptbot",
	"claudebot",
	"oai-searchbot",
	"ccbot",
	"spider",
	"crawler",
	"scraper",

	// Link previewers / unfurlers
	"slackbot",
	"facebookexternalhit",
	"facebot",
	"twitterbot",
	"whatsapp",
	"discordbot",
	"telegrambot",
	"linkedinbot",
	"pinterest",
	"embedly",
	"skypeuripreview",
	"vkshare",
	"quora link preview",
	"redditbot",
	"snapchat",
	"line-poker",
	"kakaotalk-scrap",

	// Headless / automation / CLI clients / monitors
	"headlesschrome",
	"phantomjs",
	"playwright",
	"puppeteer",
	"selenium",
	"curl/",
	"wget/",
	"python-requests",
	"python-urllib",
	"go-http-client",
	"axios/",
	"node-fetch",
	"okhttp",
	"apache-httpclient",
	"libwww-perl",
	"uptimerobot",
	"pingdom",
	"statuscake",
	"datadog",
	"newrelicpinger",
	"site24x7",
}

// IsBotUserAgent reports whether the User-Agent string matches known crawlers,
// link previewers, headless browsers, or automated HTTP clients.
func IsBotUserAgent(ua string) bool {
	trimmed := strings.TrimSpace(ua)
	if trimmed == "" {
		return false
	}

	lower := strings.ToLower(trimmed)
	for _, token := range knownBotSubstrings {
		if strings.Contains(lower, token) {
			return true
		}
	}

	return containsStandaloneWord(lower, "bot")
}

// containsStandaloneWord checks if word appears in s not immediately adjacent to ASCII letters.
// This catches tokens like "my-bot/1.0" or "custom_bot" without false-positiving on device names like "Cubot".
func containsStandaloneWord(s, word string) bool {
	offset := 0
	for {
		idx := strings.Index(s[offset:], word)
		if idx < 0 {
			return false
		}
		start := offset + idx
		end := start + len(word)

		leftOK := start == 0 || !isASCIILetter(s[start-1])
		rightOK := end == len(s) || !isASCIILetter(s[end])
		if leftOK && rightOK {
			return true
		}

		offset = start + 1
	}
}

func isASCIILetter(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z')
}
