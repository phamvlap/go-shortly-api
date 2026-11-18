package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	appErrors "github.com/phamvlap/shortly-api/internal/application/errors"
	"github.com/phamvlap/shortly-api/internal/application/ports"
	"github.com/phamvlap/shortly-api/internal/domain/refresh_token"
)

type LoginInput struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

type LoginOutput struct {
	AccessToken           string `json:"access_token"`
	RefreshToken          string `json:"refresh_token"`
	ExpiresIn             int64  `json:"expires_in"`
	IssuedAt              int64  `json:"issued_at"`
	ExpiresAt             int64  `json:"expires_at"`
	RefreshTokenExpiresAt int64  `json:"refresh_token_expires_at"`
}

type LoginUseCase struct {
	userRepository         ports.UserRepository
	passwordHasher         ports.PasswordHasher
	refreshTokenRepository ports.RefreshTokenRepository
	jwtAuth                ports.JWTAuth
	refreshTokenTTL        time.Duration
	dummyHash              string
}

func NewLoginUseCase(
	userRepository ports.UserRepository,
	passwordHasher ports.PasswordHasher,
	refreshTokenRepository ports.RefreshTokenRepository,
	jwtAuth ports.JWTAuth,
	refreshTokenTTL time.Duration,
) (*LoginUseCase, error) {
	dummyHash, err := passwordHasher.Hash(uuid.NewString())
	if err != nil {
		return nil, appErrors.BadRequestError("failed to generate dummy hash", err)
	}

	return &LoginUseCase{
		userRepository:         userRepository,
		passwordHasher:         passwordHasher,
		refreshTokenRepository: refreshTokenRepository,
		jwtAuth:                jwtAuth,
		refreshTokenTTL:        refreshTokenTTL,
		dummyHash:              dummyHash,
	}, nil
}

func generateOpaqueToken() (raw string, hashed []byte, err error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", nil, err
	}
	raw = base64.URLEncoding.EncodeToString(b)
	sum := sha256.Sum256([]byte(raw))
	return raw, sum[:], nil
}

func (uc *LoginUseCase) Execute(ctx context.Context, input LoginInput) (*LoginOutput, error) {
	// Validate the input
	validate := validator.New()
	if err := validate.Struct(input); err != nil {
		return nil, appErrors.BadRequestError("validation error: "+err.Error(), err)
	}

	// Find the user by email
	userEntity, err := uc.userRepository.FindByEmail(ctx, input.Email)
	if err != nil {
		return nil, appErrors.UnauthorizedError("invalid email or password", err)
	}

	// Compare the provided password with the stored hashed password
	if err := uc.passwordHasher.Compare(userEntity.Password, input.Password); err != nil {
		return nil, appErrors.UnauthorizedError("invalid email or password", err)
	}

	// Issue a new access token
	accessToken, err := uc.jwtAuth.Issue(userEntity.ID)
	if err != nil {
		return nil, appErrors.BadRequestError("failed to issue access token", err)
	}

	// Generate a new refresh token
	rawRefreshToken, hashedRefreshToken, err := generateOpaqueToken()
	if err != nil {
		return nil, appErrors.BadRequestError("failed to generate refresh token", err)
	}

	// Create a new refresh token entity
	refreshTokenEntity, err := refresh_token.NewRefreshToken(
		userEntity.ID,
		uuid.New(),
		hashedRefreshToken,
		time.Now().UTC().Add(uc.refreshTokenTTL),
	)
	if err != nil {
		return nil, appErrors.BadRequestError("failed to create refresh token", err)
	}

	// Store the refresh token in the repository
	if err := uc.refreshTokenRepository.Create(ctx, refreshTokenEntity); err != nil {
		return nil, appErrors.BadRequestError("failed to store refresh token", err)
	}

	// Return the login output
	return &LoginOutput{
		AccessToken:           accessToken.AccessToken,
		RefreshToken:          rawRefreshToken,
		ExpiresIn:             accessToken.ExpiresIn,
		IssuedAt:              accessToken.IssuedAt,
		ExpiresAt:             accessToken.ExpiredAt,
		RefreshTokenExpiresAt: refreshTokenEntity.ExpiresAt.Unix(),
	}, nil
}
