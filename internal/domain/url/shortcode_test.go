package url

import (
	"strings"
	"testing"
)

func TestIsValidShortCode(t *testing.T) {
	tests := []struct {
		name string
		code string
		want bool
	}{
		{name: "empty", code: "", want: false},
		{name: "min length", code: "a", want: true},
		{name: "default length mixed base62", code: "aB3xY90", want: true},
		{name: "max length", code: strings.Repeat("A", MaxShortCodeLength), want: true},
		{name: "exceeds max length", code: strings.Repeat("a", MaxShortCodeLength+1), want: false},
		{name: "all alphabet chars valid in chunks", code: ShortCodeAlphabet[:MaxShortCodeLength], want: true},
		{name: "contains dot", code: "favicon.ico", want: false},
		{name: "contains hyphen", code: "wp-admin", want: false},
		{name: "contains underscore", code: "abc_123", want: false},
		{name: "contains space", code: "abc 123", want: false},
		{name: "contains slash", code: "abc/def", want: false},
		{name: "contains non-ascii", code: "abcé123", want: false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := IsValidShortCode(tc.code); got != tc.want {
				t.Fatalf("IsValidShortCode(%q) = %v, want %v", tc.code, got, tc.want)
			}
		})
	}
}

func TestShortCodeAlphabetEveryCharacterValid(t *testing.T) {
	for i := 0; i < len(ShortCodeAlphabet); i++ {
		ch := ShortCodeAlphabet[i : i+1]
		if !IsValidShortCode(ch) {
			t.Fatalf("expected alphabet character %q to pass IsValidShortCode", ch)
		}
	}
}
