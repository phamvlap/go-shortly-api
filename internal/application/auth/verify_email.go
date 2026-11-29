package auth

import (
	"bytes"
	"context"
	"net/mail"
	"time"

	apperrors "github.com/phamvlap/shortly-api/internal/application/errors"
	"github.com/phamvlap/shortly-api/internal/application/ports"
	"github.com/phamvlap/shortly-api/internal/application/validate"
	"github.com/phamvlap/shortly-api/internal/domain/user"
	"github.com/phamvlap/shortly-api/internal/domain/verification_code"
)

type VerifyEmailInput struct {
	Email string `validate:"required,email"`
	Token string `validate:"required,min=6,max=6"`
}

type VerifyEmailUseCase struct {
	userRepository             ports.UserRepository
	verificationCodeRepository ports.VerificationCodeRepository
	secretKey                  []byte
}

func NewVerifyEmailUseCase(
	userRepository ports.UserRepository,
	verificationCodeRepository ports.VerificationCodeRepository,
	secretKey []byte,
) *VerifyEmailUseCase {
	return &VerifyEmailUseCase{
		userRepository:             userRepository,
		verificationCodeRepository: verificationCodeRepository,
		secretKey:                  bytes.Clone(secretKey),
	}
}

func (uc *VerifyEmailUseCase) Execute(ctx context.Context, input VerifyEmailInput) error {
	if err := validate.Struct(input); err != nil {
		return err
	}

	email := input.Email
	token := input.Token

	// Validate the email format
	if _, err := mail.ParseAddress(email); err != nil {
		return apperrors.ValidationError("invalid email format", err)
	}

	// Find the user by email and check if the email is already verified
	userEntity, err := uc.userRepository.FindByEmail(ctx, email)
	if err != nil {
		return err
	}

	if userEntity.IsSuspended() {
		return user.ErrUserSuspended
	}

	// Check if the user's email is already verified
	if userEntity.IsEmailVerified() {
		return user.ErrEmailAlreadyVerified
	}

	// Verify the token
	activeCodeEntity, err := uc.verificationCodeRepository.FindLatestActiveByUserID(ctx, userEntity.ID, verification_code.PurposeEmailVerification)
	if err != nil {
		return err
	}
	if activeCodeEntity == nil {
		return verification_code.ErrNotFound
	}

	if activeCodeEntity.IsUsed() || activeCodeEntity.IsExpired() {
		return verification_code.ErrExpiredOrUsed
	}

	if !activeCodeEntity.Verify(uc.secretKey, token) {
		return verification_code.ErrInvalidCode
	}

	// Mark the verification code as used
	now := time.Now().UTC()
	activeCodeEntity.UsedAt = &now
	if err := uc.verificationCodeRepository.MarkAsUsed(ctx, activeCodeEntity.ID, now); err != nil {
		return err
	}

	// Mark the user's email as verified
	if err := uc.userRepository.MarkEmailAsVerified(ctx, userEntity.ID, now); err != nil {
		return err
	}

	return nil
}
