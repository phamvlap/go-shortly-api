package http

import (
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/logger"
	"github.com/gofiber/fiber/v3/middleware/recover"
	"github.com/phamvlap/shortly-api/internal/config"
	"github.com/phamvlap/shortly-api/internal/transport/http/handler"
	"github.com/phamvlap/shortly-api/internal/transport/http/middleware"
	"github.com/phamvlap/shortly-api/internal/transport/http/router"
)

func NewServer(
	appCfg config.AppConfig,
	swaggerCfg config.SwaggerConfig,
	proxyCfg config.HTTPProxyConfig,
	healthHandler *handler.HealthHandler,
	authHandler *handler.AuthHandler,
	profileHandler *handler.ProfileHandler,
	urlHandler *handler.URLHandler,
	tagHandler *handler.TagHandler,
	analyticsHandler *handler.AnalyticsHandler,
	authMiddleware *middleware.AuthMiddleware,
) *fiber.App {
	fiberCfg := fiber.Config{
		ErrorHandler: middleware.ErrorHandler,
	}
	if proxyCfg.TrustProxy {
		fiberCfg.TrustProxy = true
		fiberCfg.ProxyHeader = proxyCfg.ProxyHeader
		fiberCfg.TrustProxyConfig = fiber.TrustProxyConfig{
			Proxies: proxyCfg.TrustedProxies,
		}
	}

	app := fiber.New(fiberCfg)

	app.Use(recover.New())
	app.Use(logger.New())
	app.Use(
		cors.New(cors.Config{
			AllowOrigins: []string{"*"},
			AllowMethods: []string{"GET", "POST", "PUT", "PATCH", "DELETE"},
			AllowHeaders: []string{"Origin", "Content-Type", "Accept", "Authorization"},
		}),
	)

	// Register routes
	router.Register(app, router.Dependencies{
		AppConfig:        appCfg,
		SwaggerConfig:    swaggerCfg,
		HealthHandler:    healthHandler,
		AuthHandler:      authHandler,
		ProfileHandler:   profileHandler,
		URLHandler:       urlHandler,
		TagHandler:       tagHandler,
		AnalyticsHandler: analyticsHandler,
		AuthMiddleware:   authMiddleware,
	})

	return app
}
