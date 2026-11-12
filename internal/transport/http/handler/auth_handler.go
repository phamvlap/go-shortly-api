package handler

import (
	"github.com/gofiber/fiber/v3"
	"github.com/phamvlap/shortly-api/internal/application/auth"
	"github.com/phamvlap/shortly-api/internal/transport/http/request"
	"github.com/phamvlap/shortly-api/internal/transport/http/response"
)

type AuthHandler struct {
	getStartedUseCase *auth.GetStartedUseCase
	registerUseCase   *auth.RegisterUseCase
}

func NewAuthHandler(getStartedUseCase *auth.GetStartedUseCase, registerUseCase *auth.RegisterUseCase) *AuthHandler {
	return &AuthHandler{
		getStartedUseCase: getStartedUseCase,
		registerUseCase:   registerUseCase,
	}
}

// GetStarted godoc
//
// @Summary Get started with the application
// @Description Get started with the application by providing an email address
// @Tags Auth
// @Accept json
// @Produce json
// @Param getStartedRequest body request.GetStartedRequest true "Get Started Request"
// @Success 200 {object} response.GetStartedResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
// @Router /api/v1/auth/get-started [post]
func (h *AuthHandler) GetStarted(c fiber.Ctx) error {
	body := new(request.GetStartedRequest)

	if err := c.Bind().Body(&body); err != nil {
		return err
	}

	user, err := h.getStartedUseCase.Execute(c.Context(), auth.GetStartedInput{
		Email: body.Email,
	})

	if err != nil {
		return err
	}

	return c.Status(fiber.StatusOK).JSON(response.ToGetStartedResponse(body.Email, user))
}

// Register godoc
//
// @Summary Register a new user
// @Description Register a new user with email and password
// @Tags Auth
// @Accept json
// @Produce json
// @Param registerRequest body request.RegisterRequest true "Register Request"
// @Success 201 {object} response.UserResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
// @Router /api/v1/auth/register [post]
func (h *AuthHandler) Register(c fiber.Ctx) error {
	body := new(request.RegisterRequest)

	if err := c.Bind().Body(&body); err != nil {
		return err
	}

	user, err := h.registerUseCase.Execute(c.Context(), auth.RegisterInput{
		Email:    body.Email,
		Password: body.Password,
	})

	if err != nil {
		return err
	}

	return c.Status(fiber.StatusCreated).JSON(response.ToUserResponse(user))
}
