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
	forgotPasswordUseCase     *auth.ForgotPasswordUseCase
	verifyResetCodeUseCase    *auth.VerifyResetCodeUseCase
	resetPasswordUseCase      *auth.ResetPasswordUseCase
}

func NewAuthHandler(
	getStartedUseCase *auth.GetStartedUseCase,
	registerUseCase *auth.RegisterUseCase,
	verifyEmailUseCase *auth.VerifyEmailUseCase,
	resendVerificationUseCase *auth.ResendVerificationUseCase,
	loginUseCase *auth.LoginUseCase,
	refreshUseCase *auth.RefreshUseCase,
	logoutUseCase *auth.LogoutUseCase,
	forgotPasswordUseCase *auth.ForgotPasswordUseCase,
	verifyResetCodeUseCase *auth.VerifyResetCodeUseCase,
	resetPasswordUseCase *auth.ResetPasswordUseCase,
) *AuthHandler {
	return &AuthHandler{
		getStartedUseCase:         getStartedUseCase,
		registerUseCase:           registerUseCase,
		verifyEmailUseCase:        verifyEmailUseCase,
		resendVerificationUseCase: resendVerificationUseCase,
		loginUseCase:              loginUseCase,
		refreshUseCase:            refreshUseCase,
		logoutUseCase:             logoutUseCase,
		forgotPasswordUseCase:     forgotPasswordUseCase,
		verifyResetCodeUseCase:    verifyResetCodeUseCase,
		resetPasswordUseCase:      resetPasswordUseCase,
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
	var body request.GetStartedRequest

	if err := c.Bind().Body(&body); err != nil {
		return err
	}

	output, err := h.getStartedUseCase.Execute(c.Context(), auth.GetStartedInput{
		Email: body.Email,
	})

	if err != nil {
		return err
	}

	return c.Status(fiber.StatusOK).JSON(response.ToGetStartedResponse(output.Email, output.User))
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
	var body request.RegisterRequest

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
	var body request.VerifyEmailRequest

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
	var body request.ResendVerificationRequest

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
	var body request.LoginRequest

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
	var body request.RefreshRequest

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
	var body request.LogoutRequest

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

// @Summary		Request password reset code
// @Description	Send a 6-digit password reset verification code to the user's email if an active verified account exists
// @Tags			Auth
// @Accept			json
// @Produce		json
// @Param			forgotPasswordRequest	body		request.ForgotPasswordRequest	true	"Forgot Password Request"
// @Success		202						{object}	response.ForgotPasswordResponse
// @Failure		400						{object}	response.ErrorResponse
// @Failure		500						{object}	response.ErrorResponse
// @Router			/api/v1/auth/forgot-password [post]
func (h *AuthHandler) ForgotPassword(c fiber.Ctx) error {
	var body request.ForgotPasswordRequest
	if err := c.Bind().Body(&body); err != nil {
		return err
	}

	if err := h.forgotPasswordUseCase.Execute(c.Context(), auth.ForgotPasswordInput{
		Email: body.Email,
	}); err != nil {
		return err
	}

	return c.Status(fiber.StatusAccepted).JSON(response.ForgotPasswordResponse{
		Message: "If an account exists for this email, a password reset code has been sent.",
	})
}

// @Summary		Verify password reset code
// @Description	Verify the 6-digit password reset code and issue a short-lived reset token
// @Tags			Auth
// @Accept			json
// @Produce		json
// @Param			verifyResetCodeRequest	body		request.VerifyResetCodeRequest	true	"Verify Reset Code Request"
// @Success		200						{object}	response.VerifyResetCodeResponse
// @Failure		400						{object}	response.ErrorResponse
// @Failure		500						{object}	response.ErrorResponse
// @Router			/api/v1/auth/verify-reset-code [post]
func (h *AuthHandler) VerifyResetCode(c fiber.Ctx) error {
	var body request.VerifyResetCodeRequest
	if err := c.Bind().Body(&body); err != nil {
		return err
	}

	resetToken, expiresAt, err := h.verifyResetCodeUseCase.Execute(c.Context(), auth.VerifyResetCodeInput{
		Email: body.Email,
		Token: body.Token,
	})
	if err != nil {
		return err
	}

	return c.Status(fiber.StatusOK).JSON(response.VerifyResetCodeResponse{
		ResetToken: resetToken,
		ExpiresAt:  expiresAt,
	})
}

// @Summary		Reset password
// @Description	Reset user password using a verified reset token and revoke all active refresh tokens
// @Tags			Auth
// @Accept			json
// @Produce		json
// @Param			resetPasswordRequest	body		request.ResetPasswordRequest	true	"Reset Password Request"
// @Success		200						{object}	response.ResetPasswordResponse
// @Failure		400						{object}	response.ErrorResponse
// @Failure		500						{object}	response.ErrorResponse
// @Router			/api/v1/auth/reset-password [post]
func (h *AuthHandler) ResetPassword(c fiber.Ctx) error {
	var body request.ResetPasswordRequest
	if err := c.Bind().Body(&body); err != nil {
		return err
	}

	if err := h.resetPasswordUseCase.Execute(c.Context(), auth.ResetPasswordInput{
		ResetToken:  body.ResetToken,
		NewPassword: body.NewPassword,
	}); err != nil {
		return err
	}

	return c.Status(fiber.StatusOK).JSON(response.ResetPasswordResponse{
		Message: "Password has been reset successfully.",
	})
}
