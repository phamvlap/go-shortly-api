package worker

import (
	"context"
	"encoding/json"

	"github.com/hibiken/asynq"
	"github.com/phamvlap/shortly-api/internal/application/ports"
	"github.com/phamvlap/shortly-api/internal/infrastructure/mailer"
)

type EmailHandler struct {
	mailer mailer.Mailer
}

func NewEmailHandler(m mailer.Mailer) *EmailHandler {
	return &EmailHandler{
		mailer: m,
	}
}

func (h *EmailHandler) HandleSendRegisterVerificationEmailTask(ctx context.Context, task *asynq.Task) error {
	var payload ports.RegisterVerificationEmailPayload

	if err := json.Unmarshal(task.Payload(), &payload); err != nil {
		return err
	}

	return h.mailer.SendRegistrationVerificationEmail(ctx, payload.Email, payload.Token)
}

func (h *EmailHandler) HandleSendPasswordResetEmailTask(ctx context.Context, task *asynq.Task) error {
	var payload ports.PasswordResetEmailPayload

	if err := json.Unmarshal(task.Payload(), &payload); err != nil {
		return err
	}

	return h.mailer.SendPasswordResetEmail(ctx, payload.Email, payload.Token)
}
