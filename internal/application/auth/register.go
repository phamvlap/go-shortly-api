package auth

import (
	"context"
	"errors"
	"net/mail"
	"time"
	"unicode/utf8"

	"github.com/go-playground/validator/v10"
	apperrors "github.com/phamvlap/shortly-api/internal/application/errors"
	"github.com/phamvlap/shortly-api/internal/application/ports"
	"github.com/phamvlap/shortly-api/internal/domain/user"
	"github.com/phamvlap/shortly-api/internal/domain/verification_code"
	"github.com/phamvlap/shortly-api/internal/infrastructure/random"
)

const (
	UsernameLength      = 8
	MaxUsernameRetries  = 5
	VerificationCodeTTL = 10 * time.Minute
	MinPasswordLength   = 8
	MaxPasswordLength   = 72
)

type RegisterInput struct {
	Email    string `validate:"required,email"`
	Password string `validate:"required,min=8,max=72"`
}

type RegisterUseCase struct {
	userRepository             ports.UserRepository
	verificationCodeRepository ports.VerificationCodeRepository
	passwordHasher             ports.PasswordHasher
	taskProducer               ports.TaskProducer
	secretKey                  []byte
}

func NewRegisterUseCase(
	userRepository ports.UserRepository,
	verificationCodeRepository ports.VerificationCodeRepository,
	passwordHasher ports.PasswordHasher,
	taskProducer ports.TaskProducer,
	secretKey []byte,
) *RegisterUseCase {
	return &RegisterUseCase{
		userRepository:             userRepository,
		verificationCodeRepository: verificationCodeRepository,
		passwordHasher:             passwordHasher,
		taskProducer:               taskProducer,
		secretKey:                  secretKey,
	}
}

func (uc *RegisterUseCase) Execute(ctx context.Context, input RegisterInput) (*user.User, error) {
	// Validate the input
	validate := validator.New()
	err := validate.Struct(input)
	if err != nil {
		return nil, apperrors.ValidationError("validation failed", err)
	}

	email := input.Email
	password := input.Password

	// Validate the email format
	if _, err := mail.ParseAddress(email); err != nil {
		return nil, apperrors.ValidationError("invalid email format", err)
	}

	// Validate the password length
	if utf8.RuneCountInString(password) < MinPasswordLength || len(password) > MaxPasswordLength {
		return nil, apperrors.ValidationError("password must be between 8 and 72 characters", nil)
	}

	// Check if the email already exists in the repository
	exists, err := uc.userRepository.ExistsByEmail(ctx, email)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, user.ErrEmailAlreadyExists
	}

	// Hash the password
	hashedPassword, err := uc.passwordHasher.Hash(password)
	if err != nil {
		return nil, err
	}

	var createdUser *user.User

	for attempt := 0; attempt < MaxUsernameRetries; attempt++ {
		// Generate a random username
		candidateUsername, err := random.GenerateRandomString("", UsernameLength)
		if err != nil {
			return nil, err
		}

		// Create a new user entity
		userEntity, err := user.NewUser(email, candidateUsername, hashedPassword)
		if err != nil {
			return nil, err
		}

		// Attempt to create the user in the repository
		err = uc.userRepository.Create(ctx, userEntity)
		if err == nil {
			createdUser = userEntity
			break
		}

		// If the error is due to a duplicate email, return an error immediately
		if errors.Is(err, user.ErrEmailAlreadyExists) {
			return nil, user.ErrEmailAlreadyExists
		}

		// If the error is due to a duplicate username, we can retry with a new random username
		if errors.Is(err, user.ErrUsernameAlreadyExists) {
			continue
		}

		return nil, err
	}

	if createdUser == nil {
		return nil, err
	}

	// Generate a verification code for email verification
	verificationCodeEntity, code, err := verification_code.NewVerificationCode(
		uc.secretKey,
		createdUser.ID,
		verification_code.PurposeEmailVerification,
		VerificationCodeTTL,
	)
	if err != nil {
		return nil, err
	}

	// Save the verification code in the repository
	if err := uc.verificationCodeRepository.Save(ctx, verificationCodeEntity); err != nil {
		return nil, err
	}

	// Enqueue a task to send the registration verification email
	uc.taskProducer.EnqueueRegisterVerificationEmailTask(
		ctx,
		ports.RegisterVerificationEmailPayload{
			Email: createdUser.Email,
			Token: code,
		},
	)

	return createdUser, nil
}
