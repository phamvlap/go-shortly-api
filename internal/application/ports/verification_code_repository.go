package ports

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/phamvlap/shortly-api/internal/domain/verificationcode"
)

type VerificationCodeRepository interface {
	Save(ctx context.Context, entity *verificationcode.VerificationCode) error
	FindLatestByUserIDForUpdate(ctx context.Context, userID uuid.UUID, purpose verificationcode.Purpose) (*verificationcode.VerificationCode, error)
	FindByCodeHashForUpdate(ctx context.Context, codeHash string, purpose verificationcode.Purpose) (*verificationcode.VerificationCode, error)
	MarkAsUsed(ctx context.Context, codeID uuid.UUID, usedAt time.Time) error
	InvalidatePreviousActiveCodes(ctx context.Context, userID uuid.UUID, purpose verificationcode.Purpose) error
}
