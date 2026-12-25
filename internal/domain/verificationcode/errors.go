package verificationcode

import "errors"

var (
	ErrNotFound                = errors.New("verification code not found")
	ErrExpiredOrUsed           = errors.New("verification code is expired or already used")
	ErrInvalidCode             = errors.New("invalid verification code")
	ErrInvalidResetToken       = errors.New("invalid reset token")
	ErrResetTokenExpiredOrUsed = errors.New("reset token is expired or already used")
)
