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
	ID              uuid.UUID  `json:"id"`
	Email           string     `json:"email"`
	Username        string     `json:"username"`
	Password        string     `json:"password"`
	IsSuperUser     bool       `json:"is_superuser"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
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

	id, err := uuid.NewV7()

	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	return &User{
		ID:              id,
		Email:           email,
		Username:        username,
		Password:        password,
		IsSuperUser:     false,
		EmailVerifiedAt: nil,
		CreatedAt:       now,
		UpdatedAt:       now,
	}, nil
}

func (u *User) IsEmailVerified() bool {
	return u.EmailVerifiedAt != nil
}
