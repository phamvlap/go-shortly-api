package handler

import (
	"context"
	"time"

	"github.com/gofiber/fiber/v3"
)

type HealthHandler struct {
	checkPostgres func(ctx context.Context) error
	checkRedis    func(ctx context.Context) error
}

type HealthResponse struct {
	Status string `json:"status"`
}

type LiveResponse struct {
	Status    string    `json:"status"`
	Timestamp time.Time `json:"timestamp"`
}

type DependencyStatus struct {
	Name   string  `json:"name"`
	Status string  `json:"status"`
	Error  *string `json:"error"`
}

type ReadyResponse struct {
	Status       string             `json:"status"`
	Dependencies []DependencyStatus `json:"dependencies"`
	Timestamp    time.Time          `json:"timestamp"`
}

func NewHealthHandler(checkPostgres func(ctx context.Context) error, checkRedis func(ctx context.Context) error) *HealthHandler {
	return &HealthHandler{
		checkPostgres: checkPostgres,
		checkRedis:    checkRedis,
	}
}

func (h *HealthHandler) Health(c fiber.Ctx) error {
	return c.Status(fiber.StatusOK).JSON(HealthResponse{
		Status: "healthy",
	})
}

func (h *HealthHandler) Live(c fiber.Ctx) error {
	return c.Status(fiber.StatusOK).JSON(LiveResponse{
		Status:    "alive",
		Timestamp: time.Now().UTC(),
	})
}

func (h *HealthHandler) Ready(c fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(c.Context(), 5*time.Second)
	defer cancel()

	var dependencies []DependencyStatus

	postgresErr := h.checkPostgres(ctx)
	redisErr := h.checkRedis(ctx)

	dependencies = append(dependencies, DependencyStatus{
		Name:   "postgres",
		Status: getServiceStatus(postgresErr),
		Error:  getErrorMessage(postgresErr),
	})
	dependencies = append(dependencies, DependencyStatus{
		Name:   "redis",
		Status: getServiceStatus(redisErr),
		Error:  getErrorMessage(redisErr),
	})

	isServiceHealthy := postgresErr == nil && redisErr == nil

	status := "ready"
	if !isServiceHealthy {
		status = "not ready"
	}

	response := ReadyResponse{
		Status:       status,
		Dependencies: dependencies,
		Timestamp:    time.Now().UTC(),
	}

	if !isServiceHealthy {
		return c.Status(fiber.StatusServiceUnavailable).JSON(response)
	}

	return c.Status(fiber.StatusOK).JSON(response)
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
