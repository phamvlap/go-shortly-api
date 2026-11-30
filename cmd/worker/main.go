package main

import (
	"log"

	"github.com/hibiken/asynq"
	"github.com/phamvlap/shortly-api/internal/config"
	"github.com/phamvlap/shortly-api/internal/infrastructure/mailer"
	"github.com/phamvlap/shortly-api/internal/infrastructure/queue"
	"github.com/phamvlap/shortly-api/internal/transport/worker"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	server := asynq.NewServer(
		queue.NewRedisClientOpt(
			cfg.Redis.GetAddress(),
			cfg.Redis.Username,
			cfg.Redis.Password,
			cfg.Redis.DB,
			cfg.Redis.TLSEnabled,
		),
		asynq.Config{
			Concurrency: 10,
			Queues: map[string]int{
				queue.QueueCritical: 6,
				queue.QueueDefault:  3,
				queue.QueueLow:      1,
			},
		},
	)

	mux := asynq.NewServeMux()

	emailService, err := mailer.NewResendMailer(
		cfg.Resend.APIKey,
		cfg.Resend.FromEmail,
	)
	if err != nil {
		log.Fatal(err)
	}
	emailHandler := worker.NewEmailHandler(emailService)

	mux.HandleFunc(queue.TypeSendRegisterVerificationEmail, emailHandler.HandleSendRegisterVerificationEmailTask)

	if err := server.Run(mux); err != nil {
		log.Fatal(err)
	}
}
