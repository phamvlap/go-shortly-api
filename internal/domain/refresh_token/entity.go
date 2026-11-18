package refresh_token

import (
	"time"

	"github.com/google/uuid"
)

type RefreshToken struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	FamilyID  uuid.UUID
	TokenHash []byte
	ExpiresAt time.Time
	RevokedAt *time.Time
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (r *RefreshToken) IsExpired(now time.Time) bool {
	return now.After(r.ExpiresAt)
}

func (r *RefreshToken) IsRevoked() bool {
	return r.RevokedAt != nil
}

func (r *RefreshToken) Check(now time.Time) error {
	if r.IsExpired(now) {
		return ErrTokenReused
	}
	if r.IsRevoked() {
		return ErrTokenReused
	}
	return nil
}

func NewRefreshToken(userID uuid.UUID, familyID uuid.UUID, tokenHash []byte, expiresAt time.Time) (*RefreshToken, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	return &RefreshToken{
		ID:        id,
		UserID:    userID,
		FamilyID:  familyID,
		TokenHash: tokenHash,
		ExpiresAt: expiresAt,
		RevokedAt: nil,
		CreatedAt: now,
		UpdatedAt: now,
	}, nil
}
