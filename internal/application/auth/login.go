package auth

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	apperrors "github.com/phamvlap/shortly-api/internal/application/errors"
	"github.com/phamvlap/shortly-api/internal/application/ports"
	"github.com/phamvlap/shortly-api/internal/application/validate"
	"github.com/phamvlap/shortly-api/internal/domain/refresh_token"
	"github.com/phamvlap/shortly-api/internal/domain/user"
)

type LoginInput struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=8,max=72"`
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
	opaqueTokenGenerator   ports.OpaqueTokenGenerator
	refreshTokenTTL        time.Duration
	dummyHash              string
}

func NewLoginUseCase(
	userRepository ports.UserRepository,
	passwordHasher ports.PasswordHasher,
	refreshTokenRepository ports.RefreshTokenRepository,
	jwtAuth ports.JWTAuth,
	opaqueTokenGenerator ports.OpaqueTokenGenerator,
	refreshTokenTTL time.Duration,
) (*LoginUseCase, error) {
	// Precompute a dummy bcrypt hash once so unknown-email logins still pay the same
	// hashing cost as real accounts, mitigating timing-based user enumeration.
	dummyHash, err := passwordHasher.Hash(uuid.NewString())
	if err != nil {
		return nil, err
	}

	return &LoginUseCase{
		userRepository:         userRepository,
		passwordHasher:         passwordHasher,
		refreshTokenRepository: refreshTokenRepository,
		jwtAuth:                jwtAuth,
		opaqueTokenGenerator:   opaqueTokenGenerator,
		refreshTokenTTL:        refreshTokenTTL,
		dummyHash:              dummyHash,
	}, nil
}

func (uc *LoginUseCase) Execute(ctx context.Context, input LoginInput) (*LoginOutput, error) {
	input.Email = normalizeEmail(input.Email)
	if err := validate.Struct(input); err != nil {
		return nil, err
	}

	// Find the user by email
	userEntity, err := uc.userRepository.FindByEmail(ctx, input.Email)
	if err != nil {
		if errors.Is(err, user.ErrUserNotFound) {
			// Run a constant-cost hash comparison to keep response latency uniform with wrong-password failures.
			_ = uc.passwordHasher.Compare(uc.dummyHash, input.Password)
			return nil, apperrors.UnauthorizedError("invalid_credentials", "invalid email or password", err)
		}
		return nil, err
	}

	// Compare the provided password with the stored hashed password
	if err := uc.passwordHasher.Compare(userEntity.Password, input.Password); err != nil {
		return nil, apperrors.UnauthorizedError("invalid_credentials", "invalid email or password", err)
	}

	if userEntity.IsSuspended() {
		return nil, user.ErrUserSuspended
	}

	if !userEntity.IsEmailVerified() {
		return nil, user.ErrEmailNotVerified
	}

	// Issue a new access token
	accessToken, err := uc.jwtAuth.Issue(userEntity.ID)
	if err != nil {
		return nil, err
	}

	// Generate a new refresh token
	rawRefreshToken, hashedRefreshToken, err := uc.opaqueTokenGenerator.Generate()
	if err != nil {
		return nil, err
	}

	// Create a new refresh token entity
	refreshTokenEntity, err := refresh_token.NewRefreshToken(
		userEntity.ID,
		uuid.New(),
		hashedRefreshToken,
		time.Now().UTC().Add(uc.refreshTokenTTL),
	)
	if err != nil {
		return nil, err
	}

	// Store the refresh token in the repository
	if err := uc.refreshTokenRepository.Create(ctx, refreshTokenEntity); err != nil {
		return nil, err
	}

	// Return the login output
	return &LoginOutput{
		AccessToken:           accessToken.AccessToken,
		RefreshToken:          rawRefreshToken,
		ExpiresIn:             accessToken.ExpiresIn,
		IssuedAt:              accessToken.IssuedAt,
		ExpiresAt:             accessToken.ExpiresAt,
		RefreshTokenExpiresAt: refreshTokenEntity.ExpiresAt.Unix(),
	}, nil
}
