package handler

import (
	"errors"

	"github.com/gofiber/fiber/v3"
	appErrors "github.com/phamvlap/shortly-api/internal/application/errors"
	"github.com/phamvlap/shortly-api/internal/application/profile"
	"github.com/phamvlap/shortly-api/internal/domain/auth"
	"github.com/phamvlap/shortly-api/internal/transport/http/middleware"
	"github.com/phamvlap/shortly-api/internal/transport/http/response"
)

type ProfileHandler struct {
	getProfileUseCase *profile.GetProfileUseCase
}

func NewProfileHandler(getProfileUseCase *profile.GetProfileUseCase) *ProfileHandler {
	return &ProfileHandler{
		getProfileUseCase: getProfileUseCase,
	}
}

// @Summary Get user profile
// @Description Get the profile of the authenticated user
// @Tags Profile
// @Security BearerAuth
// @Produce json
// @Success 200 {object} response.GetProfileResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
// @Router /api/v1/users/me [get]
func (h *ProfileHandler) GetProfile(c fiber.Ctx) error {
	principal, err := middleware.PrincipalFrom(c)
	if err != nil {
		return err
	}

	user, err := h.getProfileUseCase.Execute(c.Context(), principal.UserID)
	if errors.Is(err, auth.ErrInvalidToken) {
		return appErrors.UnauthorizedError("unauthorized", err)
	}
	if err != nil {
		return err
	}

	return c.Status(fiber.StatusOK).JSON(response.GetProfileResponse{
		ID:              user.ID,
		Email:           user.Email,
		Username:        user.Username,
		EmailVerified:   user.IsEmailVerified(),
		EmailVerifiedAt: user.EmailVerifiedAt,
		CreatedAt:       user.CreatedAt,
		UpdatedAt:       user.UpdatedAt,
	})
}
