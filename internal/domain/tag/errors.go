package tag

import "errors"

var (
	ErrInvalidTagName = errors.New("invalid tag name")
	ErrNotFound       = errors.New("tag not found")
)
