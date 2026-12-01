package auth

import (
	"context"
	"errors"
	"time"

	"github.com/phamvlap/shortly-api/internal/application/ports"
	"github.com/phamvlap/shortly-api/internal/application/validate"
	"github.com/phamvlap/shortly-api/internal/domain/refresh_token"
	"github.com/phamvlap/shortly-api/internal/domain/user"
	"github.com/phamvlap/shortly-api/internal/infrastructure/auth"
)

type RefreshInput struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
}

type RefreshOutput struct {
	AccessToken           string `json:"access_token"`
	RefreshToken          string `json:"refresh_token"`
	ExpiresIn             int64  `json:"expires_in"`
	IssuedAt              int64  `json:"issued_at"`
	ExpiresAt             int64  `json:"expires_at"`
	RefreshTokenExpiresAt int64  `json:"refresh_token_expires_at"`
}

type RefreshUseCase struct {
	txManager              ports.TransactionManager
	refreshTokenRepository ports.RefreshTokenRepository
	userRepository         ports.UserRepository
	jwtAuth                ports.JWTAuth
	refreshTokenTTL        time.Duration
}

func NewRefreshUseCase(
	txManager ports.TransactionManager,
	refreshTokenRepository ports.RefreshTokenRepository,
	userRepository ports.UserRepository,
	jwtAuth ports.JWTAuth,
	refreshTokenTTL time.Duration,
) *RefreshUseCase {
	return &RefreshUseCase{
		txManager:              txManager,
		refreshTokenRepository: refreshTokenRepository,
		userRepository:         userRepository,
		jwtAuth:                jwtAuth,
		refreshTokenTTL:        refreshTokenTTL,
	}
}

func (uc *RefreshUseCase) Execute(ctx context.Context, input RefreshInput) (*RefreshOutput, error) {
	if err := validate.Struct(input); err != nil {
		return nil, err
	}

	hashedToken := auth.HashToken(input.RefreshToken)

	var (
		deferredErr     error
		newRaw          string
		accessToken     *ports.AccessToken
		newRefreshToken *refresh_token.RefreshToken
	)

	err := uc.txManager.WithinTransaction(ctx, func(txCtx context.Context) error {
		now := time.Now().UTC()
		curRefreshToken, err := uc.refreshTokenRepository.FindByTokenHashForUpdate(txCtx, hashedToken)
		if err != nil {
			if errors.Is(err, refresh_token.ErrNotFound) {
				return refresh_token.ErrInvalidToken
			}
			return err
		}

		if curRefreshToken.IsRevoked() {
			if err := uc.refreshTokenRepository.RevokeByFamilyID(txCtx, curRefreshToken.FamilyID, now); err != nil {
				return err
			}
			// Commit the family revocation before returning ErrInvalidToken.
			deferredErr = refresh_token.ErrInvalidToken
			return nil
		}

		if curRefreshToken.IsExpired(now) {
			return refresh_token.ErrInvalidToken
		}

		userEntity, err := uc.userRepository.FindByID(txCtx, curRefreshToken.UserID)
		if err != nil {
			if errors.Is(err, user.ErrUserNotFound) {
				return refresh_token.ErrInvalidToken
			}
			return err
		}

		if userEntity.IsSuspended() {
			return user.ErrUserSuspended
		}

		if !userEntity.IsEmailVerified() {
			return user.ErrEmailNotVerified
		}

		// Issue the new access token before mutating refresh tokens so signing failures roll back cleanly.
		accessToken, err = uc.jwtAuth.Issue(userEntity.ID)
		if err != nil {
			return err
		}

		var newHash []byte
		newRaw, newHash, err = auth.GenerateOpaqueToken()
		if err != nil {
			return err
		}

		newRefreshToken, err = refresh_token.NewRefreshToken(
			userEntity.ID,
			curRefreshToken.FamilyID,
			newHash,
			now.Add(uc.refreshTokenTTL),
		)
		if err != nil {
			return err
		}

		if err := uc.refreshTokenRepository.Create(txCtx, newRefreshToken); err != nil {
			return err
		}

		return uc.refreshTokenRepository.Revoke(txCtx, curRefreshToken.ID, now)
	})
	if err != nil {
		return nil, err
	}

	if deferredErr != nil {
		return nil, deferredErr
	}

	return &RefreshOutput{
		AccessToken:           accessToken.AccessToken,
		RefreshToken:          newRaw,
		ExpiresIn:             accessToken.ExpiresIn,
		IssuedAt:              accessToken.IssuedAt,
		ExpiresAt:             accessToken.ExpiresAt,
		RefreshTokenExpiresAt: newRefreshToken.ExpiresAt.Unix(),
	}, nil
}
