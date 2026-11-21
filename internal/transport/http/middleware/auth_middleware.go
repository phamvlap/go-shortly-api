package middleware

import (
	"strings"

	"github.com/gofiber/fiber/v3"
	apperrors "github.com/phamvlap/shortly-api/internal/application/errors"
	"github.com/phamvlap/shortly-api/internal/application/ports"
)

const (
	AuthorizationSchemeBearer = "Bearer"
	AuthContextKey            = "principal"
)

type AuthMiddleware struct {
	jwtAuth ports.JWTAuth
}

func NewAuthMiddleware(jwtAuth ports.JWTAuth) *AuthMiddleware {
	return &AuthMiddleware{
		jwtAuth: jwtAuth,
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
