package middleware

import (
	"encoding/json"
	"errors"
	"log/slog"
	"time"

	"github.com/gofiber/fiber/v3"
	apperrors "github.com/phamvlap/shortly-api/internal/application/errors"
	"github.com/phamvlap/shortly-api/internal/domain/auth"
	"github.com/phamvlap/shortly-api/internal/domain/refreshtoken"
	"github.com/phamvlap/shortly-api/internal/domain/tag"
	"github.com/phamvlap/shortly-api/internal/domain/url"
	"github.com/phamvlap/shortly-api/internal/domain/user"
	"github.com/phamvlap/shortly-api/internal/domain/verificationcode"
	"github.com/phamvlap/shortly-api/internal/transport/http/response"
)

func mapKindToHTTPStatus(kind apperrors.Kind) int {
	switch kind {
	case apperrors.KindNotFound:
		return fiber.StatusNotFound
	case apperrors.KindValidation:
		return fiber.StatusBadRequest
	case apperrors.KindBadRequest:
		return fiber.StatusBadRequest
	case apperrors.KindUnauthorized:
		return fiber.StatusUnauthorized
	case apperrors.KindForbidden:
		return fiber.StatusForbidden
	case apperrors.KindConflict:
		return fiber.StatusConflict
	default:
		return fiber.StatusInternalServerError
	}
}

func mapDomainError(err error) (int, string, string, bool) {
	switch {
	case errors.Is(err, user.ErrNotFound), errors.Is(err, refreshtoken.ErrNotFound), errors.Is(err, verificationcode.ErrNotFound), errors.Is(err, url.ErrNotFound), errors.Is(err, tag.ErrNotFound):
		return fiber.StatusNotFound, "not_found", err.Error(), true

	case errors.Is(err, user.ErrEmailAlreadyExists), errors.Is(err, user.ErrUsernameAlreadyExists), errors.Is(err, url.ErrShortCodeAlreadyExists):
		return fiber.StatusConflict, "already_exists", err.Error(), true

	case errors.Is(err, url.ErrInvalidOriginalURL):
		return fiber.StatusBadRequest, "invalid_original_url", err.Error(), true

	case errors.Is(err, url.ErrInvalidTitle):
		return fiber.StatusBadRequest, "invalid_title", err.Error(), true

	case errors.Is(err, url.ErrInvalidExpiresAt):
		return fiber.StatusBadRequest, "invalid_expires_at", err.Error(), true

	case errors.Is(err, url.ErrInvalidTagIDs):
		return fiber.StatusBadRequest, "invalid_tag_ids", err.Error(), true

	case errors.Is(err, url.ErrInvalidStatus):
		return fiber.StatusBadRequest, "invalid_status", err.Error(), true

	case errors.Is(err, tag.ErrInvalidTagName):
		return fiber.StatusBadRequest, "invalid_tag_name", err.Error(), true

	case errors.Is(err, user.ErrEmailAlreadyVerified):
		return fiber.StatusBadRequest, "email_already_verified", err.Error(), true

	case errors.Is(err, user.ErrEmailNotVerified):
		return fiber.StatusForbidden, "email_not_verified", err.Error(), true

	case errors.Is(err, user.ErrSuspended):
		return fiber.StatusForbidden, "user_suspended", err.Error(), true

	case errors.Is(err, verificationcode.ErrExpiredOrUsed):
		return fiber.StatusBadRequest, "verification_code_expired", err.Error(), true

	case errors.Is(err, verificationcode.ErrInvalidCode):
		return fiber.StatusBadRequest, "invalid_verification_code", err.Error(), true

	case errors.Is(err, verificationcode.ErrInvalidResetToken):
		return fiber.StatusBadRequest, "invalid_reset_token", err.Error(), true

	case errors.Is(err, verificationcode.ErrResetTokenExpiredOrUsed):
		return fiber.StatusBadRequest, "reset_token_expired", err.Error(), true

	case errors.Is(err, auth.ErrInvalidToken), errors.Is(err, refreshtoken.ErrInvalidToken):
		return fiber.StatusUnauthorized, "unauthorized", err.Error(), true

	default:
		return 0, "", "", false
	}
}

func ErrorHandler(c fiber.Ctx, err error) error {
	// Check if the error is an AppError
	if appErr, ok := errors.AsType[*apperrors.AppError](err); ok {
		status := mapKindToHTTPStatus(appErr.Kind)

		// Internal errors
		if appErr.Kind == apperrors.KindInternal {
			slog.ErrorContext(
				c.Context(),
				"internal application error",
				"method", c.Method(),
				"path", c.Path(),
				"code", appErr.Code,
				"error", appErr.Err,
			)
			return c.Status(fiber.StatusInternalServerError).JSON(response.ErrorResponse{
				Code:    "internal_server_error",
				Message: "An unexpected error occurred",
			})
		}

		// Return the error response for known AppErrors
		return c.Status(status).JSON(response.ErrorResponse{
			Code:    appErr.Code,
			Message: appErr.Message,
			Details: response.ToFieldErrorResponse(appErr.Details...),
		})
	}

	// Check if the error is a domain error
	if status, code, message, ok := mapDomainError(err); ok {
		return c.Status(status).JSON(response.ErrorResponse{
			Code:    code,
			Message: message,
		})
	}

	// Fiber errors
	if fiberErr, ok := errors.AsType[*fiber.Error](err); ok {
		return c.Status(fiberErr.Code).JSON(response.ErrorResponse{
			Code:    "http_error",
			Message: fiberErr.Message,
		})
	}

	// Client JSON / timestamp decode errors from request body binding
	if isRequestDecodeError(err) {
		return c.Status(fiber.StatusBadRequest).JSON(response.ErrorResponse{
			Code:    "bad_request",
			Message: "Invalid request payload",
		})
	}

	// Unhandled internal errors
	slog.ErrorContext(
		c.Context(),
		"unhandled internal server error",
		"method", c.Method(),
		"path", c.Path(),
		"error", err,
	)
	return c.Status(fiber.StatusInternalServerError).JSON(response.ErrorResponse{
		Code:    "internal_server_error",
		Message: "An unexpected error occurred",
	})
}

func isRequestDecodeError(err error) bool {
	if _, ok := errors.AsType[*json.SyntaxError](err); ok {
		return true
	}
	if _, ok := errors.AsType[*json.UnmarshalTypeError](err); ok {
		return true
	}
	if _, ok := errors.AsType[*time.ParseError](err); ok {
		return true
	}
	return false
}
