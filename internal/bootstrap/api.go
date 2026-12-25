package bootstrap

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/hibiken/asynq"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"

	"github.com/phamvlap/shortly-api/internal/application/analytics"
	"github.com/phamvlap/shortly-api/internal/application/auth"
	"github.com/phamvlap/shortly-api/internal/application/ports"
	"github.com/phamvlap/shortly-api/internal/application/profile"
	"github.com/phamvlap/shortly-api/internal/application/tag"
	"github.com/phamvlap/shortly-api/internal/application/url"
	"github.com/phamvlap/shortly-api/internal/config"
	infraauth "github.com/phamvlap/shortly-api/internal/infrastructure/auth"
	infraredis "github.com/phamvlap/shortly-api/internal/infrastructure/cache/redis"
	"github.com/phamvlap/shortly-api/internal/infrastructure/persistence/postgres"
	"github.com/phamvlap/shortly-api/internal/infrastructure/persistence/postgres/repository"
	"github.com/phamvlap/shortly-api/internal/infrastructure/queue"
	"github.com/phamvlap/shortly-api/internal/transport/http"
	"github.com/phamvlap/shortly-api/internal/transport/http/handler"
	"github.com/phamvlap/shortly-api/internal/transport/http/middleware"
)

// infraDeps holds low-level external client connections owned by the API process.
type infraDeps struct {
	gormDB      *gorm.DB
	sqlDB       *sql.DB
	redisClient *redis.Client
	asynqClient *asynq.Client
}

// close releases all initialized infrastructure connections in reverse dependency order.
func (d *infraDeps) close() {
	if d.asynqClient != nil {
		if err := d.asynqClient.Close(); err != nil {
			log.Printf("close asynq client: %v", err)
		}
	}
	if d.redisClient != nil {
		if err := d.redisClient.Close(); err != nil {
			log.Printf("close redis client: %v", err)
		}
	}
	if d.sqlDB != nil {
		if err := d.sqlDB.Close(); err != nil {
			log.Printf("close postgres sql db: %v", err)
		}
	}
}

// repoDeps groups Postgres repositories and transaction management.
type repoDeps struct {
	txManager        *repository.GormTransactionManager
	user             *repository.UserRepository
	verificationCode *repository.VerificationCodeRepository
	refreshToken     *repository.RefreshTokenRepository
	url              *repository.URLRepository
	tag              *repository.TagRepository
	click            *repository.ClickRepository
}

// serviceDeps groups infrastructure-backed services (auth, queue, cache, analytics).
type serviceDeps struct {
	passwordHasher       *infraauth.BcryptHasher
	jwtAuth              *infraauth.JWTAuth
	opaqueTokenGenerator *infraauth.OpaqueTokenGenerator
	taskProducer         *queue.Producer
	urlCache             *infraredis.MultiTierURLCache
	clickTracker         *queue.ClickTracker
}

// NewAPI wires infrastructure, repositories, services, and HTTP handlers into a Fiber app.
func NewAPI(cfg *config.Config) (*fiber.App, func(), error) {
	// Connect to external infrastructure with automatic rollback if wiring fails.
	infra, err := initInfra(cfg)
	if err != nil {
		return nil, nil, err
	}

	cleanup := infra.close
	ready := false
	defer func() {
		if !ready {
			cleanup()
		}
	}()

	// Wire repositories and services, then upgrade cleanup to flush buffers before closing connections.
	repos := initRepositories(infra.gormDB)
	services, err := initServices(cfg, infra)
	if err != nil {
		return nil, nil, err
	}
	cleanup = func() {
		if services.clickTracker != nil {
			flushCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			if err := services.clickTracker.Close(flushCtx); err != nil {
				log.Printf("close click tracker: %v", err)
			}
			cancel()
		}
		services.urlCache.Close()
		infra.close()
	}

	// Build HTTP handlers and assemble the Fiber server.
	authHandler, err := buildAuthHandler(cfg, repos, services)
	if err != nil {
		return nil, nil, err
	}
	healthHandler := buildHealthHandler(infra)
	profileHandler := buildProfileHandler(repos)
	urlHandler := buildURLHandler(cfg, repos, services)
	tagHandler := buildTagHandler(repos)
	analyticsHandler := buildAnalyticsHandler(repos)

	app := http.NewServer(
		cfg.App,
		cfg.Swagger,
		cfg.HTTPProxy,
		healthHandler,
		authHandler,
		profileHandler,
		urlHandler,
		tagHandler,
		analyticsHandler,
		middleware.NewAuthMiddleware(services.jwtAuth, repos.user),
	)

	ready = true
	return app, cleanup, nil
}

// initInfra connects to Postgres, Redis, and Asynq, closing any partial connections on error.
func initInfra(cfg *config.Config) (*infraDeps, error) {
	deps := &infraDeps{}
	success := false
	defer func() {
		if !success {
			deps.close()
		}
	}()

	// Connect to Postgres and extract the underlying sql.DB handle for health checks and shutdown.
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
	deps.gormDB = gormDB

	sqlDB, err := gormDB.DB()
	if err != nil {
		return nil, fmt.Errorf("get postgres sql db handle: %w", err)
	}
	deps.sqlDB = sqlDB

	// Connect to Redis for caching and health checks.
	redisClient, err := infraredis.NewClient(
		cfg.Redis.Address(),
		cfg.Redis.Password,
		cfg.Redis.DB,
		cfg.Redis.Username,
		cfg.Redis.TLSEnabled,
	)
	if err != nil {
		return nil, fmt.Errorf("connect redis: %w", err)
	}
	deps.redisClient = redisClient

	// Initialize Asynq client for enqueueing background tasks.
	deps.asynqClient = queue.NewClient(
		cfg.Redis.Address(),
		cfg.Redis.Username,
		cfg.Redis.Password,
		cfg.Redis.DB,
		cfg.Redis.TLSEnabled,
	)

	success = true
	return deps, nil
}

// initRepositories constructs Postgres repositories and the GORM transaction manager.
func initRepositories(db *gorm.DB) *repoDeps {
	return &repoDeps{
		txManager:        repository.NewGormTransactionManager(db),
		user:             repository.NewUserRepository(db),
		verificationCode: repository.NewVerificationCodeRepository(db),
		refreshToken:     repository.NewRefreshTokenRepository(db),
		url:              repository.NewURLRepository(db),
		tag:              repository.NewTagRepository(db),
		click:            repository.NewClickRepository(db),
	}
}

// initServices constructs caches, click tracker (when enabled), auth helpers, and task producer.
func initServices(cfg *config.Config, infra *infraDeps) (*serviceDeps, error) {
	// Initialize two-tier (in-memory L1 + Redis L2) URL cache and start
	// its Redis Pub/Sub subscriber for cross-node L1 invalidation.
	urlCache, err := infraredis.NewMultiTierURLCache(infra.redisClient, 1*time.Minute)
	if err != nil {
		return nil, fmt.Errorf("init url cache: %w", err)
	}
	if err := urlCache.StartInvalidationSubscriber(context.Background()); err != nil {
		urlCache.Close()
		return nil, fmt.Errorf("start url cache invalidation subscriber: %w", err)
	}

	// Start async click micro-batcher only when click tracking is enabled.
	var clickTracker *queue.ClickTracker
	if cfg.Click.Enabled {
		clickTracker = queue.NewClickTracker(
			infra.asynqClient,
			queue.ClickTrackerConfig{
				BufferSize:    cfg.Click.BufferSize,
				BatchSize:     cfg.Click.BatchSize,
				FlushInterval: cfg.Click.FlushInterval,
				TaskMaxRetry:  cfg.Click.TaskMaxRetry,
				TaskTimeout:   cfg.Click.TaskTimeout,
				VisitorSecret: cfg.Click.VisitorSecret,
			},
			nil,
		)
	}

	return &serviceDeps{
		passwordHasher: infraauth.NewBcryptHasher(),
		jwtAuth: infraauth.NewJWTAuth(
			cfg.Auth.JWTSecretKey,
			cfg.Auth.JWTIssuer,
			cfg.Auth.JWTAudience,
			cfg.Auth.AccessTokenTTL,
		),
		opaqueTokenGenerator: infraauth.NewOpaqueTokenGenerator(),
		taskProducer:         queue.NewProducer(infra.asynqClient),
		urlCache:             urlCache,
		clickTracker:         clickTracker,
	}, nil
}

// buildHealthHandler wires Postgres and Redis ping probes into HealthHandler.
func buildHealthHandler(infra *infraDeps) *handler.HealthHandler {
	return handler.NewHealthHandler(
		func(ctx context.Context) error {
			return infra.sqlDB.PingContext(ctx)
		},
		func(ctx context.Context) error {
			return infra.redisClient.Ping(ctx).Err()
		},
	)
}

// buildAuthHandler wires authentication use cases into AuthHandler.
func buildAuthHandler(cfg *config.Config, repos *repoDeps, services *serviceDeps) (*handler.AuthHandler, error) {
	getStartedUseCase := auth.NewGetStartedUseCase(repos.user)
	registerUseCase := auth.NewRegisterUseCase(
		repos.txManager,
		repos.user,
		repos.verificationCode,
		services.passwordHasher,
		services.taskProducer,
		cfg.App.SecretKey,
	)
	verifyEmailUseCase := auth.NewVerifyEmailUseCase(
		repos.txManager,
		repos.user,
		repos.verificationCode,
		cfg.App.SecretKey,
	)
	resendVerificationUseCase := auth.NewResendVerificationUseCase(
		repos.txManager,
		repos.user,
		repos.verificationCode,
		services.taskProducer,
		cfg.App.SecretKey,
	)
	loginUseCase, err := auth.NewLoginUseCase(
		repos.user,
		services.passwordHasher,
		repos.refreshToken,
		services.jwtAuth,
		services.opaqueTokenGenerator,
		cfg.Auth.RefreshTokenTTL,
	)
	if err != nil {
		return nil, fmt.Errorf("init login use case: %w", err)
	}
	refreshUseCase := auth.NewRefreshUseCase(
		repos.txManager,
		repos.refreshToken,
		repos.user,
		services.jwtAuth,
		services.opaqueTokenGenerator,
		cfg.Auth.RefreshTokenTTL,
	)
	logoutUseCase := auth.NewLogoutUseCase(
		repos.txManager,
		repos.refreshToken,
		services.opaqueTokenGenerator,
	)
	forgotPasswordUseCase := auth.NewForgotPasswordUseCase(
		repos.txManager,
		repos.user,
		repos.verificationCode,
		services.taskProducer,
		cfg.App.SecretKey,
	)
	verifyResetCodeUseCase := auth.NewVerifyResetCodeUseCase(
		repos.txManager,
		repos.user,
		repos.verificationCode,
		services.opaqueTokenGenerator,
		cfg.App.SecretKey,
	)
	resetPasswordUseCase := auth.NewResetPasswordUseCase(
		repos.txManager,
		repos.user,
		repos.verificationCode,
		repos.refreshToken,
		services.passwordHasher,
		services.opaqueTokenGenerator,
	)

	return handler.NewAuthHandler(
		getStartedUseCase,
		registerUseCase,
		verifyEmailUseCase,
		resendVerificationUseCase,
		loginUseCase,
		refreshUseCase,
		logoutUseCase,
		forgotPasswordUseCase,
		verifyResetCodeUseCase,
		resetPasswordUseCase,
	), nil
}

// buildProfileHandler wires profile use cases into ProfileHandler.
func buildProfileHandler(repos *repoDeps) *handler.ProfileHandler {
	return handler.NewProfileHandler(profile.NewGetProfileUseCase(repos.user))
}

// buildURLHandler wires URL management and redirect resolution use cases into URLHandler.
func buildURLHandler(cfg *config.Config, repos *repoDeps, services *serviceDeps) *handler.URLHandler {
	var clickTracker ports.ClickTracker
	if services.clickTracker != nil {
		clickTracker = services.clickTracker
	}

	return handler.NewURLHandler(
		cfg.App.BaseURL,
		url.NewCreateURLUseCase(repos.txManager, repos.url, repos.tag, cfg.App.BaseHost()),
		url.NewListURLsUseCase(repos.url),
		url.NewGetURLDetailsUseCase(repos.url),
		url.NewUpdateURLUseCase(repos.txManager, repos.url, repos.tag, services.urlCache, cfg.App.BaseHost()),
		url.NewDeleteURLUseCase(repos.url, services.urlCache),
		url.NewResolveURLUseCase(repos.url, services.urlCache, clickTracker),
	)
}

// buildTagHandler wires tag management use cases into TagHandler.
func buildTagHandler(repos *repoDeps) *handler.TagHandler {
	return handler.NewTagHandler(
		tag.NewGetOrCreateTagUseCase(repos.tag),
		tag.NewListTagsUseCase(repos.tag),
	)
}

// buildAnalyticsHandler wires click analytics use cases into AnalyticsHandler.
func buildAnalyticsHandler(repos *repoDeps) *handler.AnalyticsHandler {
	return handler.NewAnalyticsHandler(
		analytics.NewGetOverviewUseCase(repos.url, repos.click),
	)
}
