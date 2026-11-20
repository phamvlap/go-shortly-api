package middleware

import (
	"strings"

	"github.com/gofiber/fiber/v3"
	appErrors "github.com/phamvlap/shortly-api/internal/application/errors"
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
			return appErrors.UnauthorizedError("unauthorized", nil)
		}

		principal, err := m.jwtAuth.Verify(rawToken)
		if err != nil {
			return appErrors.UnauthorizedError("unauthorized", err)
		}

		c.Locals(AuthContextKey, *principal)

		return c.Next()
	}
}

func PrincipalFrom(c fiber.Ctx) (ports.Principal, error) {
	return c.Locals(AuthContextKey).(ports.Principal), nil
}
