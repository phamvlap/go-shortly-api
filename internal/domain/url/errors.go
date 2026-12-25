package url

import "errors"

var (
	ErrShortCodeAlreadyExists = errors.New("short code already exists")
	ErrExhaustedRetries       = errors.New("exhausted retries for generating a unique short code")
	ErrInvalidOriginalURL     = errors.New("invalid original URL")
	ErrInvalidTitle           = errors.New("invalid URL title")
	ErrInvalidExpiresAt       = errors.New("invalid expiration timestamp")
	ErrInvalidTagIDs          = errors.New("invalid tag IDs")
	ErrInvalidStatus          = errors.New("invalid URL status")
	ErrNotFound               = errors.New("URL not found")
)
