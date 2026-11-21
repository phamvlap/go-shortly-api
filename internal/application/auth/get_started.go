package auth

import (
	"context"
	"errors"

	"github.com/go-playground/validator/v10"
	apperrors "github.com/phamvlap/shortly-api/internal/application/errors"
	"github.com/phamvlap/shortly-api/internal/application/ports"
	"github.com/phamvlap/shortly-api/internal/domain/user"
)

type GetStartedInput struct {
	Email string `validate:"required,email"`
}

type GetStartedUseCase struct {
	userRepository ports.UserRepository
}

func NewGetStartedUseCase(userRepository ports.UserRepository) *GetStartedUseCase {
	return &GetStartedUseCase{
		userRepository: userRepository,
	}
}

func (uc *GetStartedUseCase) Execute(ctx context.Context, input GetStartedInput) (*user.User, error) {
	// Validate the input
	validate := validator.New()
	err := validate.Struct(input)

	if err != nil {
		return nil, apperrors.ValidationError("validation failed", err)
	}

	// Check if the user already exists
	userEntity, err := uc.userRepository.FindByEmail(ctx, input.Email)

	// If the user does not exist, return a empty with the provided email
	if err != nil {
		if errors.Is(err, user.ErrUserNotFound) {
			return nil, nil
		}
		return nil, err
	}

	return userEntity, nil
}
