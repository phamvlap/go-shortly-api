package user

import (
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
)

var (
	InvalidEmailErr    = errors.New("invalid email")
	InvalidUsernameErr = errors.New("invalid username")
	InvalidPasswordErr = errors.New("invalid password")
)

type User struct {
	ID        uuid.UUID `json:"id"`
	Email     string    `json:"email"`
	Username  string    `json:"username"`
	Password  string    `json:"password"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func NewUser(email string, username string, password string) (*User, error) {
	email = strings.TrimSpace(strings.ToLower(email))

	if email == "" {
		return nil, InvalidEmailErr
	}

	username = strings.TrimSpace(username)
	if username == "" {
		return nil, InvalidUsernameErr
	}

	if password == "" {
		return nil, InvalidPasswordErr
	}

	now := time.Now().UTC()
	return &User{
		ID:        uuid.New(),
		Email:     email,
		Username:  username,
		Password:  password,
		CreatedAt: now,
		UpdatedAt: now,
	}, nil
}
