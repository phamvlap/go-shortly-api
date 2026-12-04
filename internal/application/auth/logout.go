package auth

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/phamvlap/shortly-api/internal/application/ports"
	"github.com/phamvlap/shortly-api/internal/domain/refresh_token"
)

type LogoutInput struct {
	RefreshToken string `json:"refresh_token"`
}

type LogoutUseCase struct {
	txManager              ports.TransactionManager
	refreshTokenRepository ports.RefreshTokenRepository
	opaqueTokenGenerator   ports.OpaqueTokenGenerator
}

func NewLogoutUseCase(
	txManager ports.TransactionManager,
	refreshTokenRepository ports.RefreshTokenRepository,
	opaqueTokenGenerator ports.OpaqueTokenGenerator,
) *LogoutUseCase {
	return &LogoutUseCase{
		txManager:              txManager,
		refreshTokenRepository: refreshTokenRepository,
		opaqueTokenGenerator:   opaqueTokenGenerator,
	}
}

func (uc *LogoutUseCase) Execute(ctx context.Context, input LogoutInput) error {
	token := strings.TrimSpace(input.RefreshToken)
	if token == "" {
		return nil
	}

	hashedToken := uc.opaqueTokenGenerator.Hash(token)

	return uc.txManager.WithinTransaction(ctx, func(txCtx context.Context) error {
		curRefreshToken, err := uc.refreshTokenRepository.FindByTokenHashForUpdate(txCtx, hashedToken)
		if err != nil {
			if errors.Is(err, refresh_token.ErrNotFound) {
				return nil
			}
			return err
		}

		// Revoke the entire token family so any concurrent rotation is invalidated as well.
		return uc.refreshTokenRepository.RevokeByFamilyID(txCtx, curRefreshToken.FamilyID, time.Now().UTC())
	})
}
