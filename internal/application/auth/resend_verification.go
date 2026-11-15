package auth

import (
	"context"
	"errors"
	"time"

	"github.com/go-playground/validator/v10"
	appErrors "github.com/phamvlap/shortly-api/internal/application/errors"
	"github.com/phamvlap/shortly-api/internal/application/ports"
	"github.com/phamvlap/shortly-api/internal/domain/user"
	"github.com/phamvlap/shortly-api/internal/domain/verification_code"
)

type ResendVerificationInput struct {
	Email string `validate:"required,email"`
}

type ResendVerificationUseCase struct {
	userRepository             ports.UserRepository
	verificationCodeRepository ports.VerificationCodeRepository
	taskProducer               ports.TaskProducer
	secretKey                  string
}

func NewResendVerificationUseCase(
	userRepository ports.UserRepository,
	verificationCodeRepository ports.VerificationCodeRepository,
	taskProducer ports.TaskProducer,
	secretKey string,
) *ResendVerificationUseCase {
	return &ResendVerificationUseCase{
		userRepository:             userRepository,
		verificationCodeRepository: verificationCodeRepository,
		taskProducer:               taskProducer,
		secretKey:                  secretKey,
	}
}

func (uc *ResendVerificationUseCase) Execute(ctx context.Context, input ResendVerificationInput) error {
	validate := validator.New()
	err := validate.Struct(input)
	if err != nil {
		return appErrors.BadRequestError("validation error: "+err.Error(), err)
	}

	// TODO: Check cooldown period for resending verification email

	// Find the user by email
	userEntity, err := uc.userRepository.FindByEmail(ctx, input.Email)
	if err != nil {
		if errors.Is(err, user.ErrUserNotFound) {
			return appErrors.BadRequestError("user not found", err)
		}
		return err
	}

	// Invalidate any existing active verification codes for the user
	err = uc.verificationCodeRepository.InvalidatePreviousActiveCodes(ctx, userEntity.ID, verification_code.PurposeEmailVerification)
	if err != nil {
		return err
	}

	// Generate a new verification code
	verificationCodeEntity, token, err := verification_code.NewVerificationCode(
		[]byte(uc.secretKey),
		userEntity.ID,
		verification_code.PurposeEmailVerification,
		10*time.Minute,
	)
	if err != nil {
		return appErrors.BadRequestError("failed to create verification code", err)
	}

	if err := uc.verificationCodeRepository.Save(ctx, verificationCodeEntity); err != nil {
		return appErrors.BadRequestError("failed to save verification code", err)
	}

	// TODO: Set a cooldown period for resending verification email

	// Enqueue a task to send the verification email
	uc.taskProducer.EnqueueRegisterVerificationEmailTask(
		ctx,
		ports.RegisterVerificationEmailPayload{
			Email: userEntity.Email,
			Token: token,
		},
	)

	return nil
}
