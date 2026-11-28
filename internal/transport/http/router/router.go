package router

import (
	"github.com/gofiber/fiber/v3"
	"github.com/phamvlap/shortly-api/internal/config"
	"github.com/phamvlap/shortly-api/internal/transport/http/handler"
	"github.com/phamvlap/shortly-api/internal/transport/http/middleware"
	"github.com/phamvlap/shortly-api/internal/transport/http/swagger"
)

type Dependencies struct {
	AppConfig      config.AppConfig
	SwaggerConfig  config.SwaggerConfig
	HealthHandler  *handler.HealthHandler
	AuthHandler    *handler.AuthHandler
	ProfileHandler *handler.ProfileHandler
	URLHandler     *handler.URLHandler
	AuthMiddleware *middleware.AuthMiddleware
}

func Register(app *fiber.App, deps Dependencies) {
	swagger.Register(app, deps.AppConfig, deps.SwaggerConfig)

	healthRouter := app.Group("/health")

	healthRouter.Get("/", deps.HealthHandler.Health)
	healthRouter.Get("/live", deps.HealthHandler.Live)
	healthRouter.Get("/ready", deps.HealthHandler.Ready)

	v1Router := app.Group("/api/v1")

	authRouter := v1Router.Group("/auth")
	authRouter.Post("/get-started", deps.AuthHandler.GetStarted)
	authRouter.Post("/register", deps.AuthHandler.Register)
	authRouter.Post("/verify-email", deps.AuthHandler.VerifyEmail)
	authRouter.Post("/resend-verification", deps.AuthHandler.ResendVerificationEmail)
	authRouter.Post("/login", deps.AuthHandler.Login)
	authRouter.Post("/refresh", deps.AuthHandler.Refresh)

	profileRouter := v1Router.Group("/users/me", deps.AuthMiddleware.Authenticate())
	profileRouter.Get("/", deps.ProfileHandler.GetProfile)

	urlRouter := v1Router.Group("/urls", deps.AuthMiddleware.Authenticate())
	urlRouter.Post("/", deps.URLHandler.CreateURL)
	urlRouter.Get("/", deps.URLHandler.ListURLs)
	urlRouter.Get("/:id", deps.URLHandler.GetURLDetails)
	urlRouter.Delete("/:id", deps.URLHandler.DeleteURL)

	// Route for resolving short URLs
	app.Get("/:code", deps.URLHandler.ResolveURL)
}
