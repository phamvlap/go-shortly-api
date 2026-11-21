package auth

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"fmt"
	"net/mail"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	apperrors "github.com/phamvlap/shortly-api/internal/application/errors"
	"github.com/phamvlap/shortly-api/internal/application/ports"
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
		secretKey:                  secretKey,
	}
}

func (uc *VerifyEmailUseCase) Execute(ctx context.Context, input VerifyEmailInput) error {
	// Validate the input
	validate := validator.New()
	err := validate.Struct(input)
	if err != nil {
		return apperrors.ValidationError("validation failed", err)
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

	if activeCodeEntity.UsedAt != nil || time.Now().UTC().After(activeCodeEntity.ExpiresAt) {
		return verification_code.ErrExpiredOrUsed
	}

	expectedCodeHash := uc.hashCode(uc.secretKey, userEntity.ID, verification_code.PurposeEmailVerification, token)
	if subtle.ConstantTimeCompare([]byte(expectedCodeHash), []byte(activeCodeEntity.CodeHash)) != 1 {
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

func (uc *VerifyEmailUseCase) hashCode(secret []byte, userID uuid.UUID, purpose verification_code.Purpose, code string) string {
	mac := hmac.New(sha256.New, secret)
	source := fmt.Sprintf("%s:%s:%s", userID.String(), purpose, code)
	mac.Write([]byte(source))
	return hex.EncodeToString(mac.Sum(nil))
}
