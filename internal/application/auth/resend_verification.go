package auth

import (
	"bytes"
	"context"

	"github.com/phamvlap/shortly-api/internal/application/ports"
	"github.com/phamvlap/shortly-api/internal/application/validate"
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
	secretKey                  []byte
}

func NewResendVerificationUseCase(
	userRepository ports.UserRepository,
	verificationCodeRepository ports.VerificationCodeRepository,
	taskProducer ports.TaskProducer,
	secretKey []byte,
) *ResendVerificationUseCase {
	return &ResendVerificationUseCase{
		userRepository:             userRepository,
		verificationCodeRepository: verificationCodeRepository,
		taskProducer:               taskProducer,
		secretKey:                  bytes.Clone(secretKey),
	}
}

func (uc *ResendVerificationUseCase) Execute(ctx context.Context, input ResendVerificationInput) error {
	if err := validate.Struct(input); err != nil {
		return err
	}

	// TODO: Check cooldown period for resending verification email

	// Find the user by email
	userEntity, err := uc.userRepository.FindByEmail(ctx, input.Email)
	if err != nil {
		return err
	}

	if userEntity.IsSuspended() {
		return user.ErrUserSuspended
	}

	// Invalidate any existing active verification codes for the user
	err = uc.verificationCodeRepository.InvalidatePreviousActiveCodes(ctx, userEntity.ID, verification_code.PurposeEmailVerification)
	if err != nil {
		return err
	}

	// Generate a new verification code
	verificationCodeEntity, token, err := verification_code.NewVerificationCode(
		uc.secretKey,
		userEntity.ID,
		verification_code.PurposeEmailVerification,
		verificationCodeTTL,
	)
	if err != nil {
		return err
	}

	if err := uc.verificationCodeRepository.Save(ctx, verificationCodeEntity); err != nil {
		return err
	}

	// TODO: Set a cooldown period for resending verification email

	// Enqueue a task to send the verification email
	return uc.taskProducer.EnqueueRegisterVerificationEmailTask(
		ctx,
		ports.RegisterVerificationEmailPayload{
			Email: userEntity.Email,
			Token: token,
		},
	)
}
