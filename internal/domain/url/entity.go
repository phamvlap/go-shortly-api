package url

import (
	"time"

	"github.com/google/uuid"
)

type Status string

const (
	StatusActive   Status = "active"
	StatusDisabled Status = "disabled"
)

type URL struct {
	ID          uuid.UUID
	UserID      uuid.UUID
	ShortCode   string
	OriginalURL string
	Status      Status
	ExpiresAt   *time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func (u *URL) IsExpired(now time.Time) bool {
	return u.ExpiresAt != nil && now.After(*u.ExpiresAt)
}

func (u *URL) IsDisabled() bool {
	return u.Status == StatusDisabled
}

func NewURL(userID uuid.UUID, shortCode string, originalURL string, expiresAt *time.Time) (*URL, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()

	return &URL{
		ID:          id,
		UserID:      userID,
		ShortCode:   shortCode,
		OriginalURL: originalURL,
		Status:      StatusActive,
		ExpiresAt:   expiresAt,
		CreatedAt:   now,
		UpdatedAt:   now,
	}, nil
}
