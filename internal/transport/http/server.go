package http

import (
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/logger"
	"github.com/phamvlap/shortly-api/internal/transport/http/handler"
	"github.com/phamvlap/shortly-api/internal/transport/http/router"
)

func NewServer(healthHandler *handler.HealthHandler) *fiber.App {
	app := fiber.New()

	app.Use(logger.New())

	// Register routes
	router.Register(app, router.Dependencies{
		HealthHandler: healthHandler,
	})

	return app
}
