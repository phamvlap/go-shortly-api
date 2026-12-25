package ports

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/phamvlap/shortly-api/internal/domain/refreshtoken"
)

type RefreshTokenRepository interface {
	Create(ctx context.Context, entity *refreshtoken.RefreshToken) error
	FindByTokenHashForUpdate(ctx context.Context, tokenHash []byte) (*refreshtoken.RefreshToken, error)
	Revoke(ctx context.Context, id uuid.UUID, revokedAt time.Time) error
	RevokeByFamilyID(ctx context.Context, familyID uuid.UUID, revokedAt time.Time) error
	RevokeAllByUserID(ctx context.Context, userID uuid.UUID, revokedAt time.Time) error
}
