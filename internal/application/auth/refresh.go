package auth

import (
	"context"
	"errors"
	"time"

	"github.com/go-playground/validator/v10"
	appErrors "github.com/phamvlap/shortly-api/internal/application/errors"
	"github.com/phamvlap/shortly-api/internal/application/ports"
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
	tx                     ports.TxManager
	refreshTokenRepository ports.RefreshTokenRepository
	userRepository         ports.UserRepository
	jwtAuth                ports.JWTAuth
	issuer                 string
	refreshTokenTTL        time.Duration
}

func NewRefreshUseCase(
	tx ports.TxManager,
	refreshTokenRepository ports.RefreshTokenRepository,
	userRepository ports.UserRepository,
	jwtAuth ports.JWTAuth,
	refreshTokenTTL time.Duration,
) *RefreshUseCase {
	return &RefreshUseCase{
		tx:                     tx,
		refreshTokenRepository: refreshTokenRepository,
		userRepository:         userRepository,
		jwtAuth:                jwtAuth,
		refreshTokenTTL:        refreshTokenTTL,
	}
}

func (uc *RefreshUseCase) Execute(ctx context.Context, input RefreshInput) (*RefreshOutput, error) {
	// Validate the input
	validate := validator.New()
	err := validate.Struct(input)

	if err != nil {
		return nil, appErrors.BadRequestError("validation error: "+err.Error(), err)
	}

	// Hash the raw refresh token
	hashedToken := auth.HashToken(input.RefreshToken)

	var deferredErr error
	var newRaw string
	var userEntity *user.User

	err = uc.tx.Do(ctx, func(ctx context.Context) error {
		now := time.Now()
		curRefreshToken, err := uc.refreshTokenRepository.FindByTokenHashForUpdate(ctx, hashedToken)

		if errors.Is(err, refresh_token.ErrNotFound) {
			deferredErr = refresh_token.ErrInvalidToken
			return nil
		}

		if err != nil {
			return err
		}

		err = curRefreshToken.Check(now)

		if err != nil {
			if errors.Is(err, refresh_token.ErrTokenReused) {
				if err := uc.refreshTokenRepository.RevokeByFamilyID(ctx, curRefreshToken.FamilyID, now); err != nil {
					return err
				}
			}
			deferredErr = refresh_token.ErrInvalidToken
			return nil
		}

		userEntity, err = uc.userRepository.FindByID(ctx, curRefreshToken.UserID)
		if err != nil {
			return err
		}

		var newHash []byte
		newRaw, newHash, err = auth.GenerateOpaqueToken()
		if err != nil {
			return err
		}

		newRefreshToken, err := refresh_token.NewRefreshToken(
			userEntity.ID,
			curRefreshToken.FamilyID,
			newHash,
			time.Now().Add(time.Duration(uc.refreshTokenTTL)*time.Second),
		)
		if err != nil {
			return err
		}

		if err := uc.refreshTokenRepository.Create(ctx, newRefreshToken); err != nil {
			return err
		}

		return uc.refreshTokenRepository.Revoke(ctx, curRefreshToken.ID, now)
	})

	if err != nil {
		return nil, err
	}

	if deferredErr != nil {
		return nil, deferredErr
	}

	// Sign a new access token for the user
	accessToken, err := uc.jwtAuth.Issue(userEntity.ID)
	if err != nil {
		return nil, appErrors.BadRequestError("failed to issue access token", err)
	}

	return &RefreshOutput{
		AccessToken:           accessToken.AccessToken,
		RefreshToken:          newRaw,
		ExpiresIn:             accessToken.ExpiresIn,
		IssuedAt:              accessToken.IssuedAt,
		ExpiresAt:             accessToken.ExpiredAt,
		RefreshTokenExpiresAt: time.Now().Add(time.Duration(uc.refreshTokenTTL) * time.Second).Unix(),
	}, nil
}
