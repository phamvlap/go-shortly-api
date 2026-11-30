package auth

import (
	"context"
	"errors"
	"net/mail"

	"github.com/phamvlap/shortly-api/internal/application/ports"
	"github.com/phamvlap/shortly-api/internal/application/validate"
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
	if err := validate.Struct(input); err != nil {
		return nil, err
	}

	// Validate the email format
	if _, err := mail.ParseAddress(input.Email); err != nil {
		return nil, err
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
