package ports

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/phamvlap/shortly-api/internal/domain/verification_code"
)

type VerificationCodeRepository interface {
	Save(ctx context.Context, entity *verification_code.VerificationCode) error
	FindLatestByUserIDForUpdate(ctx context.Context, userID uuid.UUID, purpose verification_code.Purpose) (*verification_code.VerificationCode, error)
	MarkAsUsed(ctx context.Context, codeID uuid.UUID, usedAt time.Time) error
	InvalidatePreviousActiveCodes(ctx context.Context, userID uuid.UUID, purpose verification_code.Purpose) error
}
