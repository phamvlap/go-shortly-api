package auth

import (
	"bytes"
	"context"
	"errors"
	"log/slog"

	"github.com/phamvlap/shortly-api/internal/application/ports"
	"github.com/phamvlap/shortly-api/internal/application/validate"
	"github.com/phamvlap/shortly-api/internal/domain/user"
	"github.com/phamvlap/shortly-api/internal/domain/verificationcode"
)

type ForgotPasswordInput struct {
	Email string `json:"email" validate:"required,email"`
}

type ForgotPasswordUseCase struct {
	txManager                  ports.TransactionManager
	userRepository             ports.UserRepository
	verificationCodeRepository ports.VerificationCodeRepository
	taskProducer               ports.TaskProducer
	secretKey                  []byte
}

func NewForgotPasswordUseCase(
	txManager ports.TransactionManager,
	userRepository ports.UserRepository,
	verificationCodeRepository ports.VerificationCodeRepository,
	taskProducer ports.TaskProducer,
	secretKey []byte,
) *ForgotPasswordUseCase {
	return &ForgotPasswordUseCase{
		txManager:                  txManager,
		userRepository:             userRepository,
		verificationCodeRepository: verificationCodeRepository,
		taskProducer:               taskProducer,
		secretKey:                  bytes.Clone(secretKey),
	}
}

func (uc *ForgotPasswordUseCase) Execute(ctx context.Context, input ForgotPasswordInput) error {
	input.Email = normalizeEmail(input.Email)
	if err := validate.Struct(input); err != nil {
		return err
	}

	var (
		targetEmail string
		plainCode   string
	)

	err := uc.txManager.WithinTransaction(ctx, func(txCtx context.Context) error {
		userEntity, err := uc.userRepository.FindByEmailForUpdate(txCtx, input.Email)
		if err != nil {
			if errors.Is(err, user.ErrNotFound) {
				// Silently succeed to prevent email enumeration.
				return nil
			}
			return err
		}

		if userEntity == nil || userEntity.IsSuspended() || !userEntity.IsEmailVerified() {
			return nil
		}

		if err := uc.verificationCodeRepository.InvalidatePreviousActiveCodes(
			txCtx,
			userEntity.ID,
			verificationcode.PurposePasswordReset,
		); err != nil {
			return err
		}

		codeEntity, code, err := verificationcode.NewVerificationCode(
			uc.secretKey,
			userEntity.ID,
			verificationcode.PurposePasswordReset,
			passwordResetCodeTTL,
		)
		if err != nil {
			return err
		}

		if err := uc.verificationCodeRepository.Save(txCtx, codeEntity); err != nil {
			return err
		}

		targetEmail = userEntity.Email
		plainCode = code
		return nil
	})
	if err != nil {
		return err
	}

	if targetEmail == "" || plainCode == "" {
		return nil
	}

	// Enqueue the email task only after the transaction commits.
	if err := uc.taskProducer.EnqueuePasswordResetEmailTask(
		ctx,
		ports.PasswordResetEmailPayload{
			Email: targetEmail,
			Token: plainCode,
		},
	); err != nil {
		slog.ErrorContext(
			ctx,
			"failed to enqueue password reset email",
			"email", targetEmail,
			"error", err,
		)
	}

	return nil
}
