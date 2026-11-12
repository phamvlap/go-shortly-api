package ports

import (
	"context"

	"github.com/phamvlap/shortly-api/internal/domain/user"
)

type UserRepository interface {
	Create(ctx context.Context, entity *user.User) error
	ExistsByEmail(ctx context.Context, email string) (bool, error)
	FindByEmail(ctx context.Context, email string) (*user.User, error)
}
