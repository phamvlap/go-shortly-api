package middleware

import (
	"errors"

	"github.com/gofiber/fiber/v3"
	appErrors "github.com/phamvlap/shortly-api/internal/application/errors"
	"github.com/phamvlap/shortly-api/internal/transport/http/response"
)

func ErrorHandler(c fiber.Ctx, err error) error {
	var appErr *appErrors.AppError
	if errors.As(err, &appErr) {
		return c.Status(appErr.Status).JSON(response.ErrorResponse{
			Code:    appErr.Code,
			Message: appErr.Message,
		})
	}

	var fiberErr *fiber.Error
	if errors.As(err, &fiberErr) {
		return c.Status(fiberErr.Code).JSON(response.ErrorResponse{
			Code:    "fiber_error",
			Message: fiberErr.Message,
		})
	}

	return c.Status(fiber.StatusInternalServerError).JSON(response.ErrorResponse{
		Code:    "internal_server_error",
		Message: "An unexpected error occurred",
	})
}
