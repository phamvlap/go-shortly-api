package refresh_token

import "errors"

var (
	ErrNotFound     = errors.New("refresh token not found")
	ErrInvalidToken = errors.New("invalid refresh token")
	ErrTokenExpired = errors.New("refresh token has expired")
	ErrTokenReused  = errors.New("refresh token has been reused")
)
