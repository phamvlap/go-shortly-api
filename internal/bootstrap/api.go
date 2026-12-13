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

	"github.com/phamvlap/shortly-api/internal/application/auth"
	"github.com/phamvlap/shortly-api/internal/application/ports"
	"github.com/phamvlap/shortly-api/internal/application/profile"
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

type infraDeps struct {
	gormDB      *gorm.DB
	sqlDB       *sql.DB
	redisClient *redis.Client
	asynqClient *asynq.Client
}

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

type repoDeps struct {
	txManager        *repository.GormTransactionManager
	user             *repository.UserRepository
	verificationCode *repository.VerificationCodeRepository
	refreshToken     *repository.RefreshTokenRepository
	url              *repository.URLRepository
}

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

	authHandler, err := buildAuthHandler(cfg, repos, services)
	if err != nil {
		return nil, nil, err
	}
	healthHandler := buildHealthHandler(infra)
	profileHandler := buildProfileHandler(repos)
	urlHandler := buildURLHandler(cfg, repos, services)

	app := http.NewServer(
		cfg.App,
		cfg.Swagger,
		cfg.HTTPProxy,
		healthHandler,
		authHandler,
		profileHandler,
		urlHandler,
		middleware.NewAuthMiddleware(services.jwtAuth, repos.user),
	)

	ready = true
	return app, cleanup, nil
}

func initInfra(cfg *config.Config) (*infraDeps, error) {
	deps := &infraDeps{}
	success := false
	defer func() {
		if !success {
			deps.close()
		}
	}()

	gormDB, err := postgres.NewConnection(
		cfg.DB.Host,
		cfg.DB.Port,
		cfg.DB.UserName,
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

	redisClient, err := infraredis.NewClient(
		cfg.Redis.GetAddress(),
		cfg.Redis.Password,
		cfg.Redis.DB,
		cfg.Redis.Username,
		cfg.Redis.TLSEnabled,
	)
	if err != nil {
		return nil, fmt.Errorf("connect redis: %w", err)
	}
	deps.redisClient = redisClient

	deps.asynqClient = queue.NewClient(
		cfg.Redis.GetAddress(),
		cfg.Redis.Username,
		cfg.Redis.Password,
		cfg.Redis.DB,
		cfg.Redis.TLSEnabled,
	)

	success = true
	return deps, nil
}

func initRepositories(db *gorm.DB) *repoDeps {
	return &repoDeps{
		txManager:        repository.NewGormTransactionManager(db),
		user:             repository.NewUserRepository(db),
		verificationCode: repository.NewVerificationCodeRepository(db),
		refreshToken:     repository.NewRefreshTokenRepository(db),
		url:              repository.NewURLRepository(db),
	}
}

func initServices(cfg *config.Config, infra *infraDeps) (*serviceDeps, error) {
	urlCache, err := infraredis.NewMultiTierURLCache(infra.redisClient, 1*time.Minute)
	if err != nil {
		return nil, fmt.Errorf("init url cache: %w", err)
	}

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

	return handler.NewAuthHandler(
		getStartedUseCase,
		registerUseCase,
		verifyEmailUseCase,
		resendVerificationUseCase,
		loginUseCase,
		refreshUseCase,
		logoutUseCase,
	), nil
}

func buildProfileHandler(repos *repoDeps) *handler.ProfileHandler {
	return handler.NewProfileHandler(profile.NewGetProfileUseCase(repos.user))
}

func buildURLHandler(cfg *config.Config, repos *repoDeps, services *serviceDeps) *handler.URLHandler {
	var clickTracker ports.ClickTracker
	if services.clickTracker != nil {
		clickTracker = services.clickTracker
	}

	return handler.NewURLHandler(
		cfg.App.BaseURL,
		url.NewCreateURLUseCase(repos.url, cfg.App.BaseHost()),
		url.NewListURLsUseCase(repos.url),
		url.NewGetURLDetailsUseCase(repos.url),
		url.NewDeleteURLUseCase(repos.url, services.urlCache),
		url.NewResolveURLUseCase(repos.url, services.urlCache, clickTracker),
	)
}
