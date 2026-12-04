package auth

import (
	"bytes"
	"context"
	"errors"
	"time"

	"github.com/phamvlap/shortly-api/internal/application/ports"
	"github.com/phamvlap/shortly-api/internal/application/validate"
	"github.com/phamvlap/shortly-api/internal/domain/user"
	"github.com/phamvlap/shortly-api/internal/domain/verification_code"
)

type VerifyEmailInput struct {
	Email string `json:"email" validate:"required,email"`
	Token string `json:"token" validate:"required,len=6,number"`
}

type VerifyEmailUseCase struct {
	txManager                  ports.TransactionManager
	userRepository             ports.UserRepository
	verificationCodeRepository ports.VerificationCodeRepository
	secretKey                  []byte
}

func NewVerifyEmailUseCase(
	txManager ports.TransactionManager,
	userRepository ports.UserRepository,
	verificationCodeRepository ports.VerificationCodeRepository,
	secretKey []byte,
) *VerifyEmailUseCase {
	return &VerifyEmailUseCase{
		txManager:                  txManager,
		userRepository:             userRepository,
		verificationCodeRepository: verificationCodeRepository,
		secretKey:                  bytes.Clone(secretKey),
	}
}

func (uc *VerifyEmailUseCase) Execute(ctx context.Context, input VerifyEmailInput) error {
	input.Email = normalizeEmail(input.Email)
	if err := validate.Struct(input); err != nil {
		return err
	}

	return uc.txManager.WithinTransaction(ctx, func(txCtx context.Context) error {
		userEntity, err := uc.userRepository.FindByEmailForUpdate(txCtx, input.Email)
		if err != nil {
			if errors.Is(err, user.ErrUserNotFound) {
				return verification_code.ErrInvalidCode
			}
			return err
		}

		// Return a generic error for non-eligible accounts to avoid leaking account state.
		if userEntity == nil || userEntity.IsSuspended() || userEntity.IsEmailVerified() {
			return verification_code.ErrInvalidCode
		}

		latestCode, err := uc.verificationCodeRepository.FindLatestByUserIDForUpdate(
			txCtx,
			userEntity.ID,
			verification_code.PurposeEmailVerification,
		)
		if err != nil {
			if errors.Is(err, verification_code.ErrNotFound) {
				return verification_code.ErrInvalidCode
			}
			return err
		}

		// Verify the token before checking expiration/used state so random guesses cannot probe code state.
		if !latestCode.Verify(uc.secretKey, input.Token) {
			return verification_code.ErrInvalidCode
		}

		if latestCode.IsUsed() || latestCode.IsExpired() {
			return verification_code.ErrExpiredOrUsed
		}

		now := time.Now().UTC()
		if err := uc.verificationCodeRepository.MarkAsUsed(txCtx, latestCode.ID, now); err != nil {
			return err
		}

		if err := uc.userRepository.MarkEmailAsVerified(txCtx, userEntity.ID, now); err != nil {
			if errors.Is(err, user.ErrEmailAlreadyVerified) {
				return verification_code.ErrInvalidCode
			}
			return err
		}

		return nil
	})
}
