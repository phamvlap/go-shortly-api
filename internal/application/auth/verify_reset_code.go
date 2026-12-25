package auth

import (
	"bytes"
	"context"
	"encoding/hex"
	"errors"
	"time"

	"github.com/phamvlap/shortly-api/internal/application/ports"
	"github.com/phamvlap/shortly-api/internal/application/validate"
	"github.com/phamvlap/shortly-api/internal/domain/user"
	"github.com/phamvlap/shortly-api/internal/domain/verificationcode"
)

type VerifyResetCodeInput struct {
	Email string `json:"email" validate:"required,email"`
	Token string `json:"token" validate:"required,len=6,number"`
}

type VerifyResetCodeUseCase struct {
	txManager                  ports.TransactionManager
	userRepository             ports.UserRepository
	verificationCodeRepository ports.VerificationCodeRepository
	opaqueTokenGenerator       ports.OpaqueTokenGenerator
	secretKey                  []byte
}

func NewVerifyResetCodeUseCase(
	txManager ports.TransactionManager,
	userRepository ports.UserRepository,
	verificationCodeRepository ports.VerificationCodeRepository,
	opaqueTokenGenerator ports.OpaqueTokenGenerator,
	secretKey []byte,
) *VerifyResetCodeUseCase {
	return &VerifyResetCodeUseCase{
		txManager:                  txManager,
		userRepository:             userRepository,
		verificationCodeRepository: verificationCodeRepository,
		opaqueTokenGenerator:       opaqueTokenGenerator,
		secretKey:                  bytes.Clone(secretKey),
	}
}

func (uc *VerifyResetCodeUseCase) Execute(ctx context.Context, input VerifyResetCodeInput) (string, time.Time, error) {
	input.Email = normalizeEmail(input.Email)
	if err := validate.Struct(input); err != nil {
		return "", time.Time{}, err
	}

	var (
		resetToken string
		expiresAt  time.Time
	)

	err := uc.txManager.WithinTransaction(ctx, func(txCtx context.Context) error {
		userEntity, err := uc.userRepository.FindByEmailForUpdate(txCtx, input.Email)
		if err != nil {
			if errors.Is(err, user.ErrNotFound) {
				return verificationcode.ErrInvalidCode
			}
			return err
		}

		if userEntity == nil || userEntity.IsSuspended() || !userEntity.IsEmailVerified() {
			return verificationcode.ErrInvalidCode
		}

		latestCode, err := uc.verificationCodeRepository.FindLatestByUserIDForUpdate(
			txCtx,
			userEntity.ID,
			verificationcode.PurposePasswordReset,
		)
		if err != nil {
			if errors.Is(err, verificationcode.ErrNotFound) {
				return verificationcode.ErrInvalidCode
			}
			return err
		}

		// Verify the code before checking used/expired state so random guesses cannot probe state.
		if !latestCode.Verify(uc.secretKey, input.Token) {
			return verificationcode.ErrInvalidCode
		}

		if latestCode.IsUsed() || latestCode.IsExpired() {
			return verificationcode.ErrExpiredOrUsed
		}

		now := time.Now().UTC()
		if err := uc.verificationCodeRepository.MarkAsUsed(txCtx, latestCode.ID, now); err != nil {
			return err
		}

		if err := uc.verificationCodeRepository.InvalidatePreviousActiveCodes(
			txCtx,
			userEntity.ID,
			verificationcode.PurposePasswordResetToken,
		); err != nil {
			return err
		}

		rawToken, rawHash, err := uc.opaqueTokenGenerator.Generate()
		if err != nil {
			return err
		}

		resetRecord, err := verificationcode.NewOpaqueVerificationCode(
			userEntity.ID,
			verificationcode.PurposePasswordResetToken,
			hex.EncodeToString(rawHash),
			passwordResetTokenTTL,
		)
		if err != nil {
			return err
		}

		if err := uc.verificationCodeRepository.Save(txCtx, resetRecord); err != nil {
			return err
		}

		resetToken = rawToken
		expiresAt = resetRecord.ExpiresAt
		return nil
	})
	if err != nil {
		return "", time.Time{}, err
	}

	return resetToken, expiresAt, nil
}
