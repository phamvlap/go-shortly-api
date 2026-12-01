package bootstrap

import (
	"context"
	"time"

	"github.com/gofiber/fiber/v3"
	appAuth "github.com/phamvlap/shortly-api/internal/application/auth"
	appProfile "github.com/phamvlap/shortly-api/internal/application/profile"
	appUrl "github.com/phamvlap/shortly-api/internal/application/url"
	"github.com/phamvlap/shortly-api/internal/config"
	infraAuth "github.com/phamvlap/shortly-api/internal/infrastructure/auth"
	"github.com/phamvlap/shortly-api/internal/infrastructure/cache/redis"
	"github.com/phamvlap/shortly-api/internal/infrastructure/persistence/postgres"
	"github.com/phamvlap/shortly-api/internal/infrastructure/persistence/postgres/repository"
	"github.com/phamvlap/shortly-api/internal/infrastructure/queue"
	"github.com/phamvlap/shortly-api/internal/transport/http"
	"github.com/phamvlap/shortly-api/internal/transport/http/handler"
	"github.com/phamvlap/shortly-api/internal/transport/http/middleware"
)

func NewAPI(config *config.Config) (*fiber.App, func(), error) {
	conn, connErr := postgres.NewConnection(
		config.DB.Host,
		config.DB.Port,
		config.DB.UserName,
		config.DB.Password,
		config.DB.Name,
		config.DB.SSLMode,
	)
	if connErr != nil {
		return nil, nil, connErr
	}

	sqlDB, sqlErr := conn.DB()
	if sqlErr != nil {
		return nil, nil, sqlErr
	}

	redisClient, redisErr := redis.NewClient(
		config.Redis.GetAddress(),
		config.Redis.Password,
		config.Redis.DB,
		config.Redis.Username,
		config.Redis.TLSEnabled,
	)
	if redisErr != nil {
		sqlDB.Close()
		return nil, nil, redisErr
	}

	healthHandler := handler.NewHealthHandler(
		func(ctx context.Context) error {
			// Implement your PostgreSQL health check logic here
			return sqlDB.PingContext(ctx)
		},
		func(ctx context.Context) error {
			// Implement your Redis health check logic here
			return redisClient.Ping(ctx).Err()
		},
	)

	userRepository := repository.NewUserRepository(conn)
	verificationCodeRepository := repository.NewVerificationCodeRepository(conn)
	refreshTokenRepository := repository.NewRefreshTokenRepository(conn)
	urlRepository := repository.NewURLRepository(conn)

	passwordHasher := infraAuth.NewBcryptHasher()
	asynqClient := queue.NewClient(
		config.Redis.GetAddress(),
		config.Redis.Username,
		config.Redis.Password,
		config.Redis.DB,
		config.Redis.TLSEnabled,
	)
	taskProducer := queue.NewProducer(asynqClient)

	jwtAuth := infraAuth.NewJWTAuth(
		config.Auth.JWTSecretKey,
		config.Auth.JWTIssuer,
		config.Auth.JWTAudience,
		config.Auth.AccessTokenTTL,
	)

	txManager := repository.NewGormTransactionManager(conn)

	getStartedUseCase := appAuth.NewGetStartedUseCase(userRepository)
	registerUseCase := appAuth.NewRegisterUseCase(
		txManager,
		userRepository,
		verificationCodeRepository,
		passwordHasher,
		taskProducer,
		config.App.SecretKey,
	)
	verifyEmailUseCase := appAuth.NewVerifyEmailUseCase(
		txManager,
		userRepository,
		verificationCodeRepository,
		config.App.SecretKey,
	)
	resendVerificationUseCase := appAuth.NewResendVerificationUseCase(
		txManager,
		userRepository,
		verificationCodeRepository,
		taskProducer,
		config.App.SecretKey,
	)
	loginUseCase, err := appAuth.NewLoginUseCase(
		userRepository,
		passwordHasher,
		refreshTokenRepository,
		jwtAuth,
		config.Auth.RefreshTokenTTL,
	)
	if err != nil {
		sqlDB.Close()
		redisClient.Close()
		asynqClient.Close()
		return nil, nil, err
	}
	refreshUseCase := appAuth.NewRefreshUseCase(
		txManager,
		refreshTokenRepository,
		userRepository,
		jwtAuth,
		config.Auth.RefreshTokenTTL,
	)
	logoutUseCase := appAuth.NewLogoutUseCase(
		txManager,
		refreshTokenRepository,
	)
	getProfileUseCase := appProfile.NewGetProfileUseCase(userRepository)

	urlCache := redis.NewMultiTierURLCache(redisClient, 1*time.Minute)

	createURLUseCase := appUrl.NewCreateURLUseCase(urlRepository)
	listURLsUseCase := appUrl.NewListURLsUseCase(urlRepository)
	getURLDetailsUseCase := appUrl.NewGetURLDetailsUseCase(urlRepository)
	deleteURLUseCase := appUrl.NewDeleteURLUseCase(urlRepository)
	resolveURLUseCase := appUrl.NewResolveURLUseCase(urlRepository, urlCache, nil)

	authHandler := handler.NewAuthHandler(
		getStartedUseCase,
		registerUseCase,
		verifyEmailUseCase,
		resendVerificationUseCase,
		loginUseCase,
		refreshUseCase,
		logoutUseCase,
	)
	profileHandler := handler.NewProfileHandler(getProfileUseCase)

	authMiddleware := middleware.NewAuthMiddleware(jwtAuth)
	urlHandler := handler.NewURLHandler(
		createURLUseCase,
		listURLsUseCase,
		getURLDetailsUseCase,
		deleteURLUseCase,
		resolveURLUseCase,
	)

	app := http.NewServer(
		config.App,
		config.Swagger,
		healthHandler,
		authHandler,
		profileHandler,
		urlHandler,
		authMiddleware,
	)

	cleanup := func() {
		sqlDB.Close()
		redisClient.Close()
		asynqClient.Close()
	}

	return app, cleanup, nil
}
