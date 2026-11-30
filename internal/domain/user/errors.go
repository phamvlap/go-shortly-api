package user

import "errors"

var (
	ErrEmailAlreadyExists    = errors.New("email already exists")
	ErrUsernameAlreadyExists = errors.New("username already exists")
	ErrUserNotFound          = errors.New("user not found")
	ErrExhaustedRetries      = errors.New("exhausted retries for generating a unique username")
	ErrEmailAlreadyVerified  = errors.New("email is already verified")
	ErrEmailNotVerified      = errors.New("email is not verified")
	ErrUserSuspended         = errors.New("user is suspended")
	ErrInvalidEmail          = errors.New("invalid email")
	ErrInvalidUsername       = errors.New("invalid username")
	ErrInvalidPassword       = errors.New("invalid password")
)
