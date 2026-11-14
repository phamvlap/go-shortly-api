package ports

import (
	"context"
)

type RegisterVerificationEmailPayload struct {
	Email string `json:"email"`
	Token string `json:"token"`
}

type TaskProducer interface {
	EnqueueRegisterVerificationEmailTask(ctx context.Context, payload RegisterVerificationEmailPayload) error
}
