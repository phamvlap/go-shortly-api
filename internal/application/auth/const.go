package auth

import "time"

const (
	verificationCodeTTL = 10 * time.Minute
	minPasswordLength   = 8
	maxPasswordLength   = 72
)
