package url

import (
	"slices"
	"time"

	"github.com/google/uuid"
)

const (
	MaxTitleLength = 255
	MaxTagsPerURL  = 10
)

type Status string

const (
	StatusActive   Status = "active"
	StatusDisabled Status = "disabled"
)

type URLTag struct {
	ID   uuid.UUID
	Name string
}

type URL struct {
	ID          uuid.UUID
	UserID      uuid.UUID
	ShortCode   string
	OriginalURL string
	Title       *string
	Status      Status
	Tags        []URLTag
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

func NewURL(
	userID uuid.UUID,
	shortCode string,
	originalURL string,
	title *string,
	expiresAt *time.Time,
	tags []URLTag,
) (*URL, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()

	copiedTags := make([]URLTag, 0, len(tags))
	if len(tags) > 0 {
		copiedTags = slices.Clone(tags)
	}

	return &URL{
		ID:          id,
		UserID:      userID,
		ShortCode:   shortCode,
		OriginalURL: originalURL,
		Title:       title,
		Status:      StatusActive,
		Tags:        copiedTags,
		ExpiresAt:   expiresAt,
		CreatedAt:   now,
		UpdatedAt:   now,
	}, nil
}
