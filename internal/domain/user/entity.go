package user

import (
	"time"

	"github.com/google/uuid"
)

type Status string

const (
	StatusActive    Status = "active"
	StatusSuspended Status = "suspended"
)

type User struct {
	ID              uuid.UUID  `json:"id"`
	Email           string     `json:"email"`
	Username        string     `json:"username"`
	Password        string     `json:"password"`
	IsSuperUser     bool       `json:"is_superuser"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
	Status          Status     `json:"status"`
	SuspendedAt     *time.Time `json:"suspended_at"`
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
		Status:          StatusActive,
		SuspendedAt:     nil,
		CreatedAt:       now,
		UpdatedAt:       now,
	}, nil
}

func (u *User) IsEmailVerified() bool {
	return u.EmailVerifiedAt != nil
}

func (u *User) IsSuspended() bool {
	return u.Status == StatusSuspended
}

func (u *User) Suspend(at time.Time) {
	u.Status = StatusSuspended
	u.SuspendedAt = &at
	u.UpdatedAt = at
}

func (u *User) Activate(at time.Time) {
	u.Status = StatusActive
	u.SuspendedAt = nil
	u.UpdatedAt = at
}
