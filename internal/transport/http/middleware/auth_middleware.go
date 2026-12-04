package middleware

import (
	"errors"
	"strings"

	"github.com/gofiber/fiber/v3"
	apperrors "github.com/phamvlap/shortly-api/internal/application/errors"
	"github.com/phamvlap/shortly-api/internal/application/ports"
	"github.com/phamvlap/shortly-api/internal/domain/user"
)

const (
	AuthorizationSchemeBearer = "Bearer"
	AuthContextKey            = "principal"
)

type AuthMiddleware struct {
	jwtAuth        ports.JWTAuth
	userRepository ports.UserRepository
}

func NewAuthMiddleware(jwtAuth ports.JWTAuth, userRepository ports.UserRepository) *AuthMiddleware {
	return &AuthMiddleware{
		jwtAuth:        jwtAuth,
		userRepository: userRepository,
	}
}

func (m *AuthMiddleware) Authenticate() fiber.Handler {
	return func(c fiber.Ctx) error {
		scheme, rawToken, ok := strings.Cut(c.Get(fiber.HeaderAuthorization), " ")
		if !ok || !strings.EqualFold(scheme, AuthorizationSchemeBearer) || rawToken == "" {
			return apperrors.UnauthorizedError("unauthorized", "missing or malformed authorization token", nil)
		}

		principal, err := m.jwtAuth.Verify(rawToken)
		if err != nil {
			return apperrors.UnauthorizedError("unauthorized", "invalid token", err)
		}

		userEntity, err := m.userRepository.FindByID(c.Context(), principal.UserID)
		if err != nil {
			if errors.Is(err, user.ErrUserNotFound) {
				return apperrors.UnauthorizedError("unauthorized", "invalid token", err)
			}
			return err
		}

		if userEntity.IsSuspended() {
			return user.ErrUserSuspended
		}

		if !userEntity.IsEmailVerified() {
			return user.ErrEmailNotVerified
		}

		c.Locals(AuthContextKey, *principal)

		return c.Next()
	}
}

func PrincipalFrom(c fiber.Ctx) (ports.Principal, error) {
	principal, ok := c.Locals(AuthContextKey).(ports.Principal)
	if !ok {
		return ports.Principal{}, apperrors.UnauthorizedError("unauthorized", "unauthorized", nil)
	}
	return principal, nil
}
