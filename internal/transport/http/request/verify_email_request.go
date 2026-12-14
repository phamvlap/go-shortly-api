package request

type VerifyEmailRequest struct {
	Email string `json:"email"`
	Token string `json:"token"`
}
