package ports

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/phamvlap/shortly-api/internal/domain/refresh_token"
)

type RefreshTokenRepository interface {
	Create(ctx context.Context, entity *refresh_token.RefreshToken) error
	FindByTokenHashForUpdate(ctx context.Context, tokenHash []byte) (*refresh_token.RefreshToken, error)
	Revoke(ctx context.Context, id uuid.UUID, revokedAt time.Time) error
	RevokeByFamilyID(ctx context.Context, familyID uuid.UUID, revokedAt time.Time) error
}
