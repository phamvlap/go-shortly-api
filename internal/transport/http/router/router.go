package router

import (
	"fmt"

	"github.com/gofiber/fiber/v3"
	"github.com/phamvlap/shortly-api/internal/config"
	"github.com/phamvlap/shortly-api/internal/transport/http/handler"
	"github.com/phamvlap/shortly-api/internal/transport/http/middleware"
	"github.com/phamvlap/shortly-api/internal/transport/http/swagger"
)

// Dependencies holds the configuration, handlers, and middleware required to
// wire all HTTP routes on the Fiber application.
type Dependencies struct {
	AppConfig        config.AppConfig
	SwaggerConfig    config.SwaggerConfig
	HealthHandler    *handler.HealthHandler
	AuthHandler      *handler.AuthHandler
	ProfileHandler   *handler.ProfileHandler
	URLHandler       *handler.URLHandler
	TagHandler       *handler.TagHandler
	AnalyticsHandler *handler.AnalyticsHandler
	AuthMiddleware   *middleware.AuthMiddleware
}

func (d Dependencies) validate() {
	switch {
	case d.HealthHandler == nil:
		panic(fmt.Errorf("router.Register: HealthHandler must not be nil"))
	case d.AuthHandler == nil:
		panic(fmt.Errorf("router.Register: AuthHandler must not be nil"))
	case d.ProfileHandler == nil:
		panic(fmt.Errorf("router.Register: ProfileHandler must not be nil"))
	case d.URLHandler == nil:
		panic(fmt.Errorf("router.Register: URLHandler must not be nil"))
	case d.TagHandler == nil:
		panic(fmt.Errorf("router.Register: TagHandler must not be nil"))
	case d.AnalyticsHandler == nil:
		panic(fmt.Errorf("router.Register: AnalyticsHandler must not be nil"))
	case d.AuthMiddleware == nil:
		panic(fmt.Errorf("router.Register: AuthMiddleware must not be nil"))
	}
}

// Register mounts all HTTP routes and route-level middleware onto app.
//
// Route registration order matters: static prefixes (Swagger, health checks,
// and versioned API groups) are registered before the catch-all "/:code"
// redirect route so short-code matching never shadows system or API paths.
func Register(app *fiber.App, deps Dependencies) {
	deps.validate()

	// 1. Documentation & infrastructure probes (public).
	swagger.Register(app, deps.AppConfig, deps.SwaggerConfig)
	registerHealthRoutes(app, deps.HealthHandler)

	// 2. Versioned REST API (/api/v1).
	registerV1Routes(app, deps)

	// 3. Catch-all short URL redirect (public).
	// Must remain last so single-segment static paths are matched first.
	registerRedirectRoutes(app, deps.URLHandler)
}

func registerHealthRoutes(app *fiber.App, h *handler.HealthHandler) {
	health := app.Group("/health")
	health.Get("", h.Health)
	health.Get("/live", h.Live)
	health.Get("/ready", h.Ready)
}

func registerV1Routes(app *fiber.App, deps Dependencies) {
	v1 := app.Group("/api/v1")

	// Public v1 endpoints.
	registerAuthRoutes(v1, deps.AuthHandler)

	// Protected v1 endpoints (JWT Bearer authentication required).
	protected := v1.Group("", deps.AuthMiddleware.Authenticate())
	registerProfileRoutes(protected, deps.ProfileHandler)
	registerURLRoutes(protected, deps.URLHandler)
	registerTagRoutes(protected, deps.TagHandler)
	registerAnalyticsRoutes(protected, deps.AnalyticsHandler)
}

func registerAuthRoutes(v1 fiber.Router, h *handler.AuthHandler) {
	auth := v1.Group("/auth")
	auth.Post("/get-started", h.GetStarted)
	auth.Post("/register", h.Register)
	auth.Post("/verify-email", h.VerifyEmail)
	auth.Post("/resend-verification", h.ResendVerificationEmail)
	auth.Post("/login", h.Login)
	auth.Post("/refresh", h.Refresh)
	auth.Post("/logout", h.Logout)
	auth.Post("/forgot-password", h.ForgotPassword)
	auth.Post("/verify-reset-code", h.VerifyResetCode)
	auth.Post("/reset-password", h.ResetPassword)
}

func registerProfileRoutes(protected fiber.Router, h *handler.ProfileHandler) {
	profile := protected.Group("/users/me")
	profile.Get("", h.GetProfile)
}

func registerURLRoutes(protected fiber.Router, h *handler.URLHandler) {
	urls := protected.Group("/urls")
	urls.Post("", h.CreateURL)
	urls.Get("", h.ListURLs)
	urls.Get("/:id", h.GetURLDetails)
	urls.Patch("/:id", h.UpdateURL)
	urls.Delete("/:id", h.DeleteURL)
}

func registerTagRoutes(protected fiber.Router, h *handler.TagHandler) {
	tags := protected.Group("/tags")
	tags.Post("", h.CreateTag)
	tags.Get("", h.ListTags)
}

func registerAnalyticsRoutes(protected fiber.Router, h *handler.AnalyticsHandler) {
	urls := protected.Group("/urls/:id/analytics")
	urls.Get("/overview", h.GetURLOverview)
}

func registerRedirectRoutes(app *fiber.App, h *handler.URLHandler) {
	app.Get("/:code", h.ResolveURL)
}
