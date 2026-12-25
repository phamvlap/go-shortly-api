package auth

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	apperrors "github.com/phamvlap/shortly-api/internal/application/errors"
	"github.com/phamvlap/shortly-api/internal/application/ports"
	"github.com/phamvlap/shortly-api/internal/application/validate"
	"github.com/phamvlap/shortly-api/internal/domain/user"
	"github.com/phamvlap/shortly-api/internal/domain/verificationcode"
)

type ResetPasswordInput struct {
	ResetToken  string `json:"reset_token" validate:"required"`
	NewPassword string `json:"new_password" validate:"required,min=8,max=72"`
}

type ResetPasswordUseCase struct {
	txManager                  ports.TransactionManager
	userRepository             ports.UserRepository
	verificationCodeRepository ports.VerificationCodeRepository
	refreshTokenRepository     ports.RefreshTokenRepository
	passwordHasher             ports.PasswordHasher
	opaqueTokenGenerator       ports.OpaqueTokenGenerator
}

func NewResetPasswordUseCase(
	txManager ports.TransactionManager,
	userRepository ports.UserRepository,
	verificationCodeRepository ports.VerificationCodeRepository,
	refreshTokenRepository ports.RefreshTokenRepository,
	passwordHasher ports.PasswordHasher,
	opaqueTokenGenerator ports.OpaqueTokenGenerator,
) *ResetPasswordUseCase {
	return &ResetPasswordUseCase{
		txManager:                  txManager,
		userRepository:             userRepository,
		verificationCodeRepository: verificationCodeRepository,
		refreshTokenRepository:     refreshTokenRepository,
		passwordHasher:             passwordHasher,
		opaqueTokenGenerator:       opaqueTokenGenerator,
	}
}

func (uc *ResetPasswordUseCase) Execute(ctx context.Context, input ResetPasswordInput) error {
	input.ResetToken = strings.TrimSpace(input.ResetToken)
	if err := validate.Struct(input); err != nil {
		return err
	}

	if len(input.NewPassword) > maxPasswordLength {
		return apperrors.ValidationError(
			"validation failed",
			nil,
			apperrors.FieldError{
				Field:   "new_password",
				Message: fmt.Sprintf("password must not exceed %d bytes", maxPasswordLength),
			},
		)
	}

	// Hash outside the DB transaction so bcrypt does not hold row locks.
	hashedPassword, err := uc.passwordHasher.Hash(input.NewPassword)
	if err != nil {
		return err
	}

	codeHash := hex.EncodeToString(uc.opaqueTokenGenerator.Hash(input.ResetToken))

	return uc.txManager.WithinTransaction(ctx, func(txCtx context.Context) error {
		resetRecord, err := uc.verificationCodeRepository.FindByCodeHashForUpdate(
			txCtx,
			codeHash,
			verificationcode.PurposePasswordResetToken,
		)
		if err != nil {
			if errors.Is(err, verificationcode.ErrNotFound) {
				return verificationcode.ErrInvalidResetToken
			}
			return err
		}

		if resetRecord.IsUsed() || resetRecord.IsExpired() {
			return verificationcode.ErrResetTokenExpiredOrUsed
		}

		userEntity, err := uc.userRepository.FindByID(txCtx, resetRecord.UserID)
		if err != nil {
			if errors.Is(err, user.ErrNotFound) {
				return verificationcode.ErrInvalidResetToken
			}
			return err
		}

		if userEntity == nil || userEntity.IsSuspended() {
			return verificationcode.ErrInvalidResetToken
		}

		now := time.Now().UTC()
		if err := uc.verificationCodeRepository.MarkAsUsed(txCtx, resetRecord.ID, now); err != nil {
			if errors.Is(err, verificationcode.ErrExpiredOrUsed) {
				return verificationcode.ErrResetTokenExpiredOrUsed
			}
			return err
		}

		if err := uc.userRepository.UpdatePasswordHash(txCtx, userEntity.ID, hashedPassword); err != nil {
			return err
		}

		return uc.refreshTokenRepository.RevokeAllByUserID(txCtx, userEntity.ID, now)
	})
}
