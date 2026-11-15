package ports

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/phamvlap/shortly-api/internal/domain/user"
)

type UserRepository interface {
	Create(ctx context.Context, entity *user.User) error
	ExistsByEmail(ctx context.Context, email string) (bool, error)
	FindByEmail(ctx context.Context, email string) (*user.User, error)
	MarkEmailAsVerified(ctx context.Context, userID uuid.UUID, verifiedAt time.Time) error
}
