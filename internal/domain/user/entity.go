package user

import (
	"time"

	"github.com/google/uuid"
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
