package auth

import (
	"bytes"
	"context"
	"errors"

	"github.com/phamvlap/shortly-api/internal/application/ports"
	"github.com/phamvlap/shortly-api/internal/application/validate"
	"github.com/phamvlap/shortly-api/internal/domain/user"
	"github.com/phamvlap/shortly-api/internal/domain/verification_code"
)

type ResendVerificationInput struct {
	Email string `json:"email" validate:"required,email"`
}

type ResendVerificationUseCase struct {
	txManager                  ports.TransactionManager
	userRepository             ports.UserRepository
	verificationCodeRepository ports.VerificationCodeRepository
	taskProducer               ports.TaskProducer
	secretKey                  []byte
}

func NewResendVerificationUseCase(
	txManager ports.TransactionManager,
	userRepository ports.UserRepository,
	verificationCodeRepository ports.VerificationCodeRepository,
	taskProducer ports.TaskProducer,
	secretKey []byte,
) *ResendVerificationUseCase {
	return &ResendVerificationUseCase{
		txManager:                  txManager,
		userRepository:             userRepository,
		verificationCodeRepository: verificationCodeRepository,
		taskProducer:               taskProducer,
		secretKey:                  bytes.Clone(secretKey),
	}
}

func (uc *ResendVerificationUseCase) Execute(ctx context.Context, input ResendVerificationInput) error {
	input.Email = normalizeEmail(input.Email)
	if err := validate.Struct(input); err != nil {
		return err
	}

	// TODO: Check cooldown period for resending verification email

	userEntity, err := uc.userRepository.FindByEmail(ctx, input.Email)
	if err != nil {
		if errors.Is(err, user.ErrUserNotFound) {
			return nil
		}
		return err
	}

	// Return nil without sending an email to preserve a generic 200 response for non-eligible accounts.
	if userEntity == nil || userEntity.IsSuspended() || userEntity.IsEmailVerified() {
		return nil
	}

	verificationCodeEntity, token, err := verification_code.NewVerificationCode(
		uc.secretKey,
		userEntity.ID,
		verification_code.PurposeEmailVerification,
		verificationCodeTTL,
	)
	if err != nil {
		return err
	}

	if err := uc.txManager.WithinTransaction(ctx, func(txCtx context.Context) error {
		if err := uc.verificationCodeRepository.InvalidatePreviousActiveCodes(
			txCtx,
			userEntity.ID,
			verification_code.PurposeEmailVerification,
		); err != nil {
			return err
		}
		return uc.verificationCodeRepository.Save(txCtx, verificationCodeEntity)
	}); err != nil {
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
