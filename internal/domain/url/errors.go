package url

import "errors"

var (
	ErrShortCodeAlreadyExists = errors.New("short code already exists")
	ErrExhaustedRetries       = errors.New("exhausted retries for generating a unique short code")
	ErrInvalidOriginalURL     = errors.New("invalid original URL")
	ErrURLNotFound            = errors.New("URL not found")
)
