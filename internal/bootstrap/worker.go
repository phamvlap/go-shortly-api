package bootstrap

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"time"

	"github.com/hibiken/asynq"
	appanalytics "github.com/phamvlap/shortly-api/internal/application/analytics"
	"github.com/phamvlap/shortly-api/internal/config"
	"github.com/phamvlap/shortly-api/internal/infrastructure/mailer"
	"github.com/phamvlap/shortly-api/internal/infrastructure/persistence/postgres"
	"github.com/phamvlap/shortly-api/internal/infrastructure/persistence/postgres/repository"
	"github.com/phamvlap/shortly-api/internal/infrastructure/queue"
	"github.com/phamvlap/shortly-api/internal/infrastructure/ua"
	"github.com/phamvlap/shortly-api/internal/transport/worker"
)

const partitionEnsureCronSpec = "0 0 * * *" // Daily at 00:00 UTC

// Worker owns the Asynq server, cron scheduler, and database connection for background jobs.
type Worker struct {
	server           *asynq.Server
	scheduler        *asynq.Scheduler
	mux              *asynq.ServeMux
	ensurePartitions *appanalytics.EnsureClickPartitionsUseCase
	clickEnabled     bool
	sqlDB            *sql.DB
}

// NewWorker wires Postgres, mailer, Asynq Server, and Asynq Scheduler for cmd/worker.
func NewWorker(cfg *config.Config) (*Worker, error) {
	// Connect to Postgres and close the pool if subsequent worker setup fails.
	gormDB, err := postgres.NewConnection(
		cfg.DB.Host,
		cfg.DB.Port,
		cfg.DB.Username,
		cfg.DB.Password,
		cfg.DB.Name,
		cfg.DB.SSLMode,
	)
	if err != nil {
		return nil, fmt.Errorf("connect postgres: %w", err)
	}

	sqlDB, err := gormDB.DB()
	if err != nil {
		return nil, fmt.Errorf("get postgres sql db handle: %w", err)
	}

	ready := false
	defer func() {
		if !ready {
			_ = sqlDB.Close()
		}
	}()

	emailService, err := mailer.NewResend(
		cfg.Resend.APIKey,
		cfg.Resend.FromEmail,
	)
	if err != nil {
		return nil, fmt.Errorf("init resend mailer: %w", err)
	}

	clickRepo := repository.NewClickRepository(gormDB)
	recordBatchUseCase := appanalytics.NewRecordClickBatchUseCase(clickRepo, ua.NewParser(), nil)
	ensurePartitionsUseCase := appanalytics.NewEnsureClickPartitionsUseCase(clickRepo, appanalytics.DefaultPartitionMonthsAhead)

	emailHandler := worker.NewEmailHandler(emailService)
	clickHandler := worker.NewClickHandler(recordBatchUseCase, ensurePartitionsUseCase)

	// Configure Asynq server with weighted priority queues and register task routes.
	redisOpt := queue.NewRedisClientOpt(
		cfg.Redis.Address(),
		cfg.Redis.Username,
		cfg.Redis.Password,
		cfg.Redis.DB,
		cfg.Redis.TLSEnabled,
	)

	server := asynq.NewServer(
		redisOpt,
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
	mux.HandleFunc(queue.TypeSendRegisterVerificationEmail, emailHandler.HandleSendRegisterVerificationEmailTask)
	mux.HandleFunc(queue.TypeSendPasswordResetEmail, emailHandler.HandleSendPasswordResetEmailTask)
	mux.HandleFunc(queue.TypeClickBatch, clickHandler.HandleClickBatchTask)
	mux.HandleFunc(queue.TypePartitionEnsure, clickHandler.HandlePartitionEnsureTask)

	// Configure Asynq cron scheduler for daily partition maintenance.
	scheduler := asynq.NewScheduler(redisOpt, &asynq.SchedulerOpts{
		Location: time.UTC,
	})
	if _, err := scheduler.Register(
		partitionEnsureCronSpec,
		asynq.NewTask(queue.TypePartitionEnsure, nil),
		asynq.Queue(queue.QueueLow),
		asynq.MaxRetry(3),
		asynq.Timeout(30*time.Second),
	); err != nil {
		return nil, fmt.Errorf("register partition ensure schedule: %w", err)
	}

	ready = true
	return &Worker{
		server:           server,
		scheduler:        scheduler,
		mux:              mux,
		ensurePartitions: ensurePartitionsUseCase,
		clickEnabled:     cfg.Click.Enabled,
		sqlDB:            sqlDB,
	}, nil
}

// Run starts the Asynq server and scheduler, and blocks until ctx is canceled.
func (w *Worker) Run(ctx context.Context) error {
	defer func() {
		if w.sqlDB != nil {
			if err := w.sqlDB.Close(); err != nil {
				slog.Error("close postgres sql db", "error", err)
			}
		}
	}()

	// Ensure current and upcoming click_events partitions exist before processing jobs.
	startupCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	if err := w.ensurePartitions.Execute(startupCtx, time.Now().UTC()); err != nil {
		cancel()
		if w.clickEnabled {
			return fmt.Errorf("ensure click_events partitions on startup: %w", err)
		}
		slog.Warn("failed to ensure click_events partitions on startup (click tracking disabled)", "error", err)
	} else {
		cancel()
	}

	// Start cron scheduler and task server, then block until context cancellation.
	if err := w.scheduler.Start(); err != nil {
		return fmt.Errorf("start asynq scheduler: %w", err)
	}
	defer w.scheduler.Shutdown()

	if err := w.server.Start(w.mux); err != nil {
		return fmt.Errorf("start asynq server: %w", err)
	}
	defer w.server.Shutdown()

	<-ctx.Done()
	return nil
}
