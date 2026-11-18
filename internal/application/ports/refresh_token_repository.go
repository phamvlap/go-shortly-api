package ports

import (
	"context"

	"github.com/google/uuid"
	"github.com/phamvlap/shortly-api/internal/domain/refresh_token"
)

type RefreshTokenRepository interface {
	Create(ctx context.Context, entity *refresh_token.RefreshToken) error
	FindByTokenHashForUpdate(ctx context.Context, tokenHash string) error
	RevokeByUserID(ctx context.Context, userID uuid.UUID) error
	RevokeByFamilyID(ctx context.Context, familyID uuid.UUID) error
}
