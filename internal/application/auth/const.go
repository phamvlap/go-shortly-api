package auth

import (
	"strings"
	"time"
)

const (
	verificationCodeTTL = 10 * time.Minute
	minPasswordLength   = 8
	maxPasswordLength   = 72
)

func normalizeEmail(email string) string {
	return strings.TrimSpace(strings.ToLower(email))
}
