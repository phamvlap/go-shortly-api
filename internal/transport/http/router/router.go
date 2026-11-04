package router

import (
	"github.com/gofiber/fiber/v3"
	"github.com/phamvlap/shortly-api/internal/transport/http/handler"
)

type Dependencies struct {
	HealthHandler *handler.HealthHandler
}

func Register(app *fiber.App, deps Dependencies) {
	healthRouter := app.Group("/health")

	healthRouter.Get("/", deps.HealthHandler.Health)
	healthRouter.Get("/live", deps.HealthHandler.Live)
	healthRouter.Get("/ready", deps.HealthHandler.Ready)
}
