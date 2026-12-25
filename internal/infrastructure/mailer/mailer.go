package mailer

import "context"

type Mailer interface {
	SendRegistrationVerificationEmail(ctx context.Context, email string, token string) error
	SendPasswordResetEmail(ctx context.Context, email string, token string) error
}
