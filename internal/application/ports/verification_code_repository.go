package ports

import (
	"context"

	"github.com/phamvlap/shortly-api/internal/domain/verification_code"
)

type VerificationCodeRepository interface {
	Save(ctx context.Context, entity *verification_code.VerificationCode) error
}
