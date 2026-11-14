package worker

import (
	"context"
	"encoding/json"

	"github.com/hibiken/asynq"
	"github.com/phamvlap/shortly-api/internal/application/ports"
	"github.com/phamvlap/shortly-api/internal/infrastructure/mailer"
)

type EmailHandler struct {
	Mailer mailer.Mailer
}

func NewEmailHandler(mailer mailer.Mailer) *EmailHandler {
	return &EmailHandler{
		Mailer: mailer,
	}
}

func (h *EmailHandler) HandleSendRegisterVerificationEmailTask(ctx context.Context, task *asynq.Task) error {
	var payload ports.RegisterVerificationEmailPayload

	if err := json.Unmarshal(task.Payload(), &payload); err != nil {
		return err
	}

	return h.Mailer.SendRegistrationVerificationEmail(ctx, payload.Email, payload.Token)
}
