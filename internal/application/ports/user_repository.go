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
	FindByID(ctx context.Context, id uuid.UUID) (*user.User, error)
	FindByEmail(ctx context.Context, email string) (*user.User, error)
	FindByEmailForUpdate(ctx context.Context, email string) (*user.User, error)
	MarkEmailAsVerified(ctx context.Context, userID uuid.UUID, verifiedAt time.Time) error
	UpdatePasswordHash(ctx context.Context, userID uuid.UUID, passwordHash string) error
}
