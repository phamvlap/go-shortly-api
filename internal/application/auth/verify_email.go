package auth

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	appErrors "github.com/phamvlap/shortly-api/internal/application/errors"
	"github.com/phamvlap/shortly-api/internal/application/ports"
	"github.com/phamvlap/shortly-api/internal/domain/user"
	"github.com/phamvlap/shortly-api/internal/domain/verification_code"
)

type VerifyEmailInput struct {
	Email string `validate:"required,email"`
	Token string `validate:"required"`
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
	validate := validator.New()
	err := validate.Struct(input)
	if err != nil {
		return appErrors.BadRequestError("validation error: "+err.Error(), err)
	}

	email := strings.TrimSpace(input.Email)
	token := strings.TrimSpace(input.Token)

	if _, err := mail.ParseAddress(email); err != nil {
		return appErrors.BadRequestError("invalid email format", err)
	}

	if len(token) != 6 {
		return appErrors.BadRequestError("invalid token format", nil)
	}

	// Find the user by email and check if the email is already verified
	userEntity, err := uc.userRepository.FindByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, user.ErrUserNotFound) {
			return appErrors.BadRequestError("user not found", err)
		}
		return err
	}

	if userEntity.IsEmailVerified() {
		return appErrors.BadRequestError("email is already verified", nil)
	}

	// Verify the token
	activeCodeEntity, err := uc.verificationCodeRepository.FindLatestActiveByUserID(ctx, userEntity.ID, verification_code.PurposeEmailVerification)
	if err != nil || activeCodeEntity == nil {
		return appErrors.BadRequestError("failed to find verification code", err)
	}

	if activeCodeEntity.UsedAt != nil || time.Now().UTC().After(activeCodeEntity.ExpiresAt) {
		return appErrors.BadRequestError("verification code is expired or already used", nil)
	}

	expectedCodeHash := uc.hashCode(uc.secretKey, userEntity.ID, verification_code.PurposeEmailVerification, token)
	if subtle.ConstantTimeCompare([]byte(expectedCodeHash), []byte(activeCodeEntity.CodeHash)) != 1 {
		return appErrors.BadRequestError("invalid verification code", nil)
	}

	// Mark the verification code as used
	now := time.Now().UTC()
	activeCodeEntity.UsedAt = &now
	if err := uc.verificationCodeRepository.MarkAsUsed(ctx, activeCodeEntity.ID, now); err != nil {
		return appErrors.BadRequestError("failed to mark verification code as used", err)
	}

	// Mark the user's email as verified
	if err := uc.userRepository.MarkEmailAsVerified(ctx, userEntity.ID, now); err != nil {
		return appErrors.BadRequestError("failed to mark email as verified", err)
	}

	return nil
}

func (uc *VerifyEmailUseCase) hashCode(secret []byte, userID uuid.UUID, purpose verification_code.Purpose, code string) string {
	mac := hmac.New(sha256.New, secret)
	source := fmt.Sprintf("%s:%s:%s", userID.String(), purpose, code)
	mac.Write([]byte(source))
	return hex.EncodeToString(mac.Sum(nil))
}
