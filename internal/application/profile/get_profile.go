package profile

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/phamvlap/shortly-api/internal/application/ports"
	"github.com/phamvlap/shortly-api/internal/domain/auth"
	"github.com/phamvlap/shortly-api/internal/domain/user"
)

type GetProfileUseCase struct {
	userRepository ports.UserRepository
}

func NewGetProfileUseCase(userRepository ports.UserRepository) *GetProfileUseCase {
	return &GetProfileUseCase{
		userRepository: userRepository,
	}
}

func (uc *GetProfileUseCase) Execute(ctx context.Context, userID uuid.UUID) (*user.User, error) {
	userEntity, err := uc.userRepository.FindByID(ctx, userID)
	if errors.Is(err, user.ErrUserNotFound) {
		return nil, auth.ErrInvalidToken
	}

	if err != nil {
		return nil, err
	}

	if userEntity.IsSuspended() {
		return nil, user.ErrUserSuspended
	}

	return userEntity, nil
}
