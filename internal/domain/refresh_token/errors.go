package refresh_token

import "errors"

var (
	ErrNotFound     = errors.New("refresh token not found")
	ErrInvalidToken = errors.New("invalid refresh token")
	ErrTokenReused  = errors.New("refresh token has been reused")
)
