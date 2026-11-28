package handler

import (
	"context"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/phamvlap/shortly-api/internal/transport/http/response"
)

type HealthHandler struct {
	checkPostgres func(ctx context.Context) error
	checkRedis    func(ctx context.Context) error
}

func NewHealthHandler(checkPostgres func(ctx context.Context) error, checkRedis func(ctx context.Context) error) *HealthHandler {
	return &HealthHandler{
		checkPostgres: checkPostgres,
		checkRedis:    checkRedis,
	}
}

// Health godoc
//
// @Summary Basic health check
// @Description Check if the API service is running
// @Tags Health
// @Produce json
// @Success 200 {object} response.HealthResponse
// @Router /health [get]
func (h *HealthHandler) Health(c fiber.Ctx) error {
	return c.Status(fiber.StatusOK).JSON(response.HealthResponse{
		Status: "healthy",
	})
}

// Live godoc
//
// @Summary Liveness probe
// @Description Check if the API service is alive
// @Tags Health
// @Produce json
// @Success 200 {object} response.LiveResponse
// @Router /health/live [get]
func (h *HealthHandler) Live(c fiber.Ctx) error {
	return c.Status(fiber.StatusOK).JSON(response.LiveResponse{
		Status:    "alive",
		Timestamp: time.Now().UTC(),
	})
}

// Ready godoc
//
// @Summary Readiness probe
// @Description Check if the API service and its dependencies (PostgreSQL, Redis) are ready to accept traffic
// @Tags Health
// @Produce json
// @Success 200 {object} response.ReadyResponse
// @Failure 503 {object} response.ReadyResponse
// @Router /health/ready [get]
func (h *HealthHandler) Ready(c fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(c.Context(), 5*time.Second)
	defer cancel()

	var dependencies []response.DependencyStatus

	postgresErr := h.checkPostgres(ctx)
	redisErr := h.checkRedis(ctx)

	dependencies = append(dependencies, response.DependencyStatus{
		Name:   "postgres",
		Status: getServiceStatus(postgresErr),
		Error:  getErrorMessage(postgresErr),
	})
	dependencies = append(dependencies, response.DependencyStatus{
		Name:   "redis",
		Status: getServiceStatus(redisErr),
		Error:  getErrorMessage(redisErr),
	})

	isServiceHealthy := postgresErr == nil && redisErr == nil

	status := "ready"
	if !isServiceHealthy {
		status = "not ready"
	}

	res := response.ReadyResponse{
		Status:       status,
		Dependencies: dependencies,
		Timestamp:    time.Now().UTC(),
	}

	if !isServiceHealthy {
		return c.Status(fiber.StatusServiceUnavailable).JSON(res)
	}

	return c.Status(fiber.StatusOK).JSON(res)
}

func getServiceStatus(err error) string {
	if err != nil {
		return "down"
	}
	return "up"
}

func getErrorMessage(err error) *string {
	if err != nil {
		errMsg := err.Error()
		return &errMsg
	}
	return nil
}
