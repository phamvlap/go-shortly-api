package queue

import (
	"context"
	"encoding/json"
	"time"

	"github.com/hibiken/asynq"
	"github.com/phamvlap/shortly-api/internal/application/ports"
)

type Producer struct {
	client *asynq.Client
}

var _ ports.TaskProducer = (*Producer)(nil)

func NewProducer(client *asynq.Client) *Producer {
	return &Producer{client: client}
}

func (p *Producer) EnqueueRegisterVerificationEmailTask(ctx context.Context, payload ports.RegisterVerificationEmailPayload) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	task := asynq.NewTask(TypeSendRegisterVerificationEmail, data)

	_, err = p.client.EnqueueContext(
		ctx,
		task,
		asynq.Queue(QueueDefault),
		asynq.MaxRetry(5),
		asynq.Timeout(60*time.Second),
		asynq.Retention(24*time.Hour),
	)
	return err
}

func (p *Producer) EnqueuePasswordResetEmailTask(ctx context.Context, payload ports.PasswordResetEmailPayload) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	task := asynq.NewTask(TypeSendPasswordResetEmail, data)

	_, err = p.client.EnqueueContext(
		ctx,
		task,
		asynq.Queue(QueueDefault),
		asynq.MaxRetry(5),
		asynq.Timeout(60*time.Second),
		asynq.Retention(24*time.Hour),
	)
	return err
}
