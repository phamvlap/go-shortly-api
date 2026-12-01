package handler

import (
	"github.com/gofiber/fiber/v3"
	"github.com/phamvlap/shortly-api/internal/application/auth"
	"github.com/phamvlap/shortly-api/internal/transport/http/request"
	"github.com/phamvlap/shortly-api/internal/transport/http/response"
)

type AuthHandler struct {
	getStartedUseCase         *auth.GetStartedUseCase
	registerUseCase           *auth.RegisterUseCase
	verifyEmailUseCase        *auth.VerifyEmailUseCase
	resendVerificationUseCase *auth.ResendVerificationUseCase
	loginUseCase              *auth.LoginUseCase
	refreshUseCase            *auth.RefreshUseCase
	logoutUseCase             *auth.LogoutUseCase
}

func NewAuthHandler(
	getStartedUseCase *auth.GetStartedUseCase,
	registerUseCase *auth.RegisterUseCase,
	verifyEmailUseCase *auth.VerifyEmailUseCase,
	resendVerificationUseCase *auth.ResendVerificationUseCase,
	loginUseCase *auth.LoginUseCase,
	refreshUseCase *auth.RefreshUseCase,
	logoutUseCase *auth.LogoutUseCase,
) *AuthHandler {
	return &AuthHandler{
		getStartedUseCase:         getStartedUseCase,
		registerUseCase:           registerUseCase,
		verifyEmailUseCase:        verifyEmailUseCase,
		resendVerificationUseCase: resendVerificationUseCase,
		loginUseCase:              loginUseCase,
		refreshUseCase:            refreshUseCase,
		logoutUseCase:             logoutUseCase,
	}
}

// @Summary		Get started with the application
// @Description	Get started with the application by providing an email address
// @Tags			Auth
// @Accept			json
// @Produce		json
// @Param			getStartedRequest	body		request.GetStartedRequest	true	"Get Started Request"
// @Success		200					{object}	response.GetStartedResponse
// @Failure		400					{object}	response.ErrorResponse
// @Failure		500					{object}	response.ErrorResponse
// @Router			/api/v1/auth/get-started [post]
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

// @Summary		Register a new user
// @Description	Register a new user with email and password
// @Tags			Auth
// @Accept			json
// @Produce		json
// @Param			registerRequest	body		request.RegisterRequest	true	"Register Request"
// @Success		201				{object}	response.UserResponse
// @Failure		400				{object}	response.ErrorResponse
// @Failure		409				{object}	response.ErrorResponse
// @Failure		500				{object}	response.ErrorResponse
// @Router			/api/v1/auth/register [post]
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

// @Summary		Verify user's email
// @Description	Verify user's email using a verification token
// @Tags			Auth
// @Accept			json
// @Produce		json
// @Param			verifyEmailRequest	body		request.VerifyEmailRequest	true	"Verify Email Request"
// @Success		200					{object}	response.VerifyEmailResponse
// @Failure		400					{object}	response.ErrorResponse
// @Failure		500					{object}	response.ErrorResponse
// @Router			/api/v1/auth/verify-email [post]
func (h *AuthHandler) VerifyEmail(c fiber.Ctx) error {
	body := new(request.VerifyEmailRequest)

	if err := c.Bind().Body(&body); err != nil {
		return err
	}

	err := h.verifyEmailUseCase.Execute(c.Context(), auth.VerifyEmailInput{
		Email: body.Email,
		Token: body.Token,
	})

	if err != nil {
		return err
	}

	return c.Status(fiber.StatusOK).JSON(response.VerifyEmailResponse{
		Message: "Email verified successfully",
	})
}

// @Summary		Resend verification email
// @Description	Resend verification email to the user
// @Tags			Auth
// @Accept			json
// @Produce		json
// @Param			resendVerificationRequest	body		request.ResendVerificationRequest	true	"Resend Verification Request"
// @Success		200							{object}	response.ResendVerificationResponse
// @Failure		400							{object}	response.ErrorResponse
// @Failure		500							{object}	response.ErrorResponse
// @Router			/api/v1/auth/resend-verification [post]
func (h *AuthHandler) ResendVerificationEmail(c fiber.Ctx) error {
	body := new(request.ResendVerificationRequest)

	if err := c.Bind().Body(&body); err != nil {
		return err
	}

	if err := h.resendVerificationUseCase.Execute(c.Context(), auth.ResendVerificationInput{
		Email: body.Email,
	}); err != nil {
		return err
	}

	return c.Status(fiber.StatusOK).JSON(response.ResendVerificationResponse{
		Message: "If an unverified account exists for this email, a verification code has been sent.",
	})
}

// @Summary		Login a user
// @Description	Login a user with email and password
// @Tags			Auth
// @Accept			json
// @Produce		json
// @Param			loginRequest	body		request.LoginRequest	true	"Login Request"
// @Success		200				{object}	response.LoginResponse
// @Failure		400				{object}	response.ErrorResponse
// @Failure		401				{object}	response.ErrorResponse
// @Failure		403				{object}	response.ErrorResponse
// @Failure		500				{object}	response.ErrorResponse
// @Router			/api/v1/auth/login [post]
func (h *AuthHandler) Login(c fiber.Ctx) error {
	body := new(request.LoginRequest)

	if err := c.Bind().Body(&body); err != nil {
		return err
	}

	loginOutput, err := h.loginUseCase.Execute(c.Context(), auth.LoginInput{
		Email:    body.Email,
		Password: body.Password,
	})

	if err != nil {
		return err
	}

	return c.Status(fiber.StatusOK).JSON(response.LoginResponse{
		AccessToken:           loginOutput.AccessToken,
		RefreshToken:          loginOutput.RefreshToken,
		ExpiresIn:             loginOutput.ExpiresIn,
		IssuedAt:              loginOutput.IssuedAt,
		ExpiresAt:             loginOutput.ExpiresAt,
		RefreshTokenExpiresAt: loginOutput.RefreshTokenExpiresAt,
	})
}

// @Summary		Refresh access token
// @Description	Refresh access token using a refresh token
// @Tags			Auth
// @Accept			json
// @Produce		json
// @Param			refreshRequest	body		request.RefreshRequest	true	"Refresh Request"
// @Success		200				{object}	response.RefreshResponse
// @Failure		400				{object}	response.ErrorResponse
// @Failure		401				{object}	response.ErrorResponse
// @Failure		403				{object}	response.ErrorResponse
// @Failure		500				{object}	response.ErrorResponse
// @Router			/api/v1/auth/refresh [post]
func (h *AuthHandler) Refresh(c fiber.Ctx) error {
	body := new(request.RefreshRequest)

	if err := c.Bind().Body(&body); err != nil {
		return err
	}

	refreshOutput, err := h.refreshUseCase.Execute(c.Context(), auth.RefreshInput{
		RefreshToken: body.RefreshToken,
	})

	if err != nil {
		return err
	}

	return c.Status(fiber.StatusOK).JSON(response.RefreshResponse{
		AccessToken:           refreshOutput.AccessToken,
		RefreshToken:          refreshOutput.RefreshToken,
		ExpiresIn:             refreshOutput.ExpiresIn,
		IssuedAt:              refreshOutput.IssuedAt,
		ExpiresAt:             refreshOutput.ExpiresAt,
		RefreshTokenExpiresAt: refreshOutput.RefreshTokenExpiresAt,
	})
}

// @Summary		Logout user session
// @Description	Revoke a refresh token session. Always succeeds even if the refresh token is missing, unknown, or already revoked.
// @Tags			Auth
// @Accept			json
// @Produce		json
// @Param			logoutRequest	body	request.LogoutRequest	false	"Logout Request"
// @Success		204
// @Failure		400	{object}	response.ErrorResponse
// @Failure		500	{object}	response.ErrorResponse
// @Router			/api/v1/auth/logout [post]
func (h *AuthHandler) Logout(c fiber.Ctx) error {
	body := new(request.LogoutRequest)

	// Allow an empty body without triggering content-type bind errors when refresh_token is omitted.
	if len(c.Body()) > 0 {
		if err := c.Bind().Body(&body); err != nil {
			return err
		}
	}

	if err := h.logoutUseCase.Execute(c.Context(), auth.LogoutInput{
		RefreshToken: body.RefreshToken,
	}); err != nil {
		return err
	}

	return c.SendStatus(fiber.StatusNoContent)
}
