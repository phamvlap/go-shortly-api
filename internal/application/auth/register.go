package auth

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"

	apperrors "github.com/phamvlap/shortly-api/internal/application/errors"
	"github.com/phamvlap/shortly-api/internal/application/ports"
	"github.com/phamvlap/shortly-api/internal/application/validate"
	"github.com/phamvlap/shortly-api/internal/domain/user"
	"github.com/phamvlap/shortly-api/internal/domain/verification_code"
	"github.com/phamvlap/shortly-api/pkg/random"
)

const (
	defaultUsernameLength        = 8
	maxUsernameGenerationRetries = 5
)

type RegisterInput struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=8,max=72"`
}

type RegisterUseCase struct {
	txManager                  ports.TransactionManager
	userRepository             ports.UserRepository
	verificationCodeRepository ports.VerificationCodeRepository
	passwordHasher             ports.PasswordHasher
	taskProducer               ports.TaskProducer
	secretKey                  []byte
}

func NewRegisterUseCase(
	txManager ports.TransactionManager,
	userRepository ports.UserRepository,
	verificationCodeRepository ports.VerificationCodeRepository,
	passwordHasher ports.PasswordHasher,
	taskProducer ports.TaskProducer,
	secretKey []byte,
) *RegisterUseCase {
	return &RegisterUseCase{
		txManager:                  txManager,
		userRepository:             userRepository,
		verificationCodeRepository: verificationCodeRepository,
		passwordHasher:             passwordHasher,
		taskProducer:               taskProducer,
		secretKey:                  bytes.Clone(secretKey),
	}
}

func (uc *RegisterUseCase) Execute(ctx context.Context, input RegisterInput) (*user.User, error) {
	input.Email = normalizeEmail(input.Email)
	if err := validate.Struct(input); err != nil {
		return nil, err
	}

	email := input.Email
	password := input.Password

	// Bcrypt enforces a 72-byte ceiling (validator's max=72 counts runes, not bytes).
	if len(password) > maxPasswordLength {
		return nil, apperrors.ValidationError(
			"validation failed",
			nil,
			apperrors.FieldError{
				Field:   "password",
				Message: fmt.Sprintf("password must not exceed %d bytes", maxPasswordLength),
			},
		)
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

	var (
		createdUser      *user.User
		verificationCode string
	)

	// Each attempt runs in its own transaction so a username collision rolls back cleanly
	// instead of leaving a PostgreSQL transaction in an aborted state (25P02).
	for range maxUsernameGenerationRetries {
		candidateUsername, err := random.GenerateRandomString("", defaultUsernameLength)
		if err != nil {
			return nil, err
		}

		userEntity, err := user.NewUser(email, candidateUsername, hashedPassword)
		if err != nil {
			return nil, err
		}

		verificationCodeEntity, code, err := verification_code.NewVerificationCode(
			uc.secretKey,
			userEntity.ID,
			verification_code.PurposeEmailVerification,
			verificationCodeTTL,
		)
		if err != nil {
			return nil, err
		}

		err = uc.txManager.WithinTransaction(ctx, func(txCtx context.Context) error {
			if err := uc.userRepository.Create(txCtx, userEntity); err != nil {
				return err
			}
			return uc.verificationCodeRepository.Save(txCtx, verificationCodeEntity)
		})
		if err == nil {
			createdUser = userEntity
			verificationCode = code
			break
		}

		if errors.Is(err, user.ErrEmailAlreadyExists) {
			return nil, user.ErrEmailAlreadyExists
		}

		if errors.Is(err, user.ErrUsernameAlreadyExists) {
			continue
		}

		return nil, err
	}

	if createdUser == nil {
		return nil, user.ErrExhaustedRetries
	}

	// Enqueue the email task only after the database transaction has committed.
	// The user is already persisted, so log enqueue failures instead of failing registration;
	// the user can recover via /resend-verification.
	if err := uc.taskProducer.EnqueueRegisterVerificationEmailTask(
		ctx,
		ports.RegisterVerificationEmailPayload{
			Email: createdUser.Email,
			Token: verificationCode,
		},
	); err != nil {
		slog.ErrorContext(
			ctx,
			"failed to enqueue registration verification email",
			"user_id", createdUser.ID,
			"error", err,
		)
	}

	return createdUser, nil
}
