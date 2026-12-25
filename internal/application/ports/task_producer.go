package ports

import (
	"context"
)

type RegisterVerificationEmailPayload struct {
	Email string `json:"email"`
	Token string `json:"token"`
}

type PasswordResetEmailPayload struct {
	Email string `json:"email"`
	Token string `json:"token"`
}

type TaskProducer interface {
	EnqueueRegisterVerificationEmailTask(ctx context.Context, payload RegisterVerificationEmailPayload) error
	EnqueuePasswordResetEmailTask(ctx context.Context, payload PasswordResetEmailPayload) error
}
