package response

import "time"

type ForgotPasswordResponse struct {
	Message string `json:"message"`
}

type VerifyResetCodeResponse struct {
	ResetToken string    `json:"reset_token"`
	ExpiresAt  time.Time `json:"expires_at"`
}

type ResetPasswordResponse struct {
	Message string `json:"message"`
}
