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
		asynq.RedisClientOpt{
			Addr:     cfg.Redis.Host + ":" + cfg.Redis.Port,
			Username: cfg.Redis.Username,
			Password: cfg.Redis.Password,
			DB:       cfg.Redis.DB,
		},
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
