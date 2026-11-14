package auth

import (
	"context"
	"errors"
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"

	appErrors "github.com/phamvlap/shortly-api/internal/application/errors"
	"github.com/phamvlap/shortly-api/internal/application/ports"
	"github.com/phamvlap/shortly-api/internal/domain/user"
	"github.com/phamvlap/shortly-api/internal/domain/verification_code"
	"github.com/phamvlap/shortly-api/internal/infrastructure/random"
)

const (
	usernameLength      = 8
	maxUsernameRetries  = 5
	verificationCodeTTL = 10 * time.Minute
)

type RegisterInput struct {
	Email    string
	Password string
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
	// Normalize and validate the email
	email := strings.TrimSpace(strings.ToLower(input.Email))

	if _, err := mail.ParseAddress(email); err != nil {
		return nil, appErrors.BadRequestError("invalid email format", err)
	}

	// Validate the password length
	if utf8.RuneCountInString(input.Password) < 8 || len(input.Password) > 72 {
		return nil, appErrors.BadRequestError("password must be between 8 and 72 characters", nil)
	}

	// Check if the email already exists in the repository
	exists, err := uc.userRepository.ExistsByEmail(ctx, email)
	if err != nil {
		return nil, appErrors.BadRequestError("failed to check if email exists", err)
	}
	if exists {
		return nil, appErrors.ConflictError("email already exists", errors.New("email already exists"))
	}

	// Hash the password
	hashedPassword, err := uc.passwordHasher.Hash(input.Password)
	if err != nil {
		return nil, appErrors.BadRequestError("failed to hash password", err)
	}

	var createdUser *user.User

	for attempt := 0; attempt < maxUsernameRetries; attempt++ {
		// Generate a random username
		candidateUsername, err := random.GenerateRandomString("", usernameLength)
		if err != nil {
			return nil, appErrors.BadRequestError("failed to generate random username", err)
		}

		// Create a new user entity
		userEntity, err := user.NewUser(email, candidateUsername, hashedPassword)
		if err != nil {
			return nil, appErrors.BadRequestError("failed to create user entity", err)
		}

		// Attempt to create the user in the repository
		err = uc.userRepository.Create(ctx, userEntity)
		if err == nil {
			createdUser = userEntity
			break
		}

		// If the error is due to a duplicate email, return an error immediately
		if errors.Is(err, user.ErrEmailAlreadyExists) {
			return nil, appErrors.ConflictError("email already exists", err)
		}

		// If the error is due to a duplicate username, we can retry with a new random username
		if errors.Is(err, user.ErrUsernameAlreadyExists) {
			continue
		}

		return nil, appErrors.BadRequestError("failed to create user", err)
	}

	if createdUser == nil {
		return nil, appErrors.BadRequestError("failed to generate a unique username after multiple attempts", nil)
	}

	// Generate a verification code for email verification
	verificationCodeEntity, code, err := verification_code.NewVerificationCode(
		uc.secretKey,
		createdUser.ID,
		verification_code.PurposeEmailVerification,
		verificationCodeTTL,
	)
	if err != nil {
		return nil, appErrors.BadRequestError("failed to create verification code", err)
	}

	// Save the verification code in the repository
	if err := uc.verificationCodeRepository.Save(ctx, verificationCodeEntity); err != nil {
		return nil, appErrors.BadRequestError("failed to save verification code", err)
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
