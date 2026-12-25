package request

type VerifyResetCodeRequest struct {
	Email string `json:"email" binding:"required"`
	Token string `json:"token" binding:"required"`
}
