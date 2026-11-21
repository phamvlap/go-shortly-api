package verification_code

import "errors"

var (
	ErrNotFound      = errors.New("verification code not found")
	ErrExpiredOrUsed = errors.New("verification code is expired or already used")
	ErrInvalidCode   = errors.New("invalid verification code")
)
