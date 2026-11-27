package validate

import (
	"errors"

	"github.com/go-playground/validator/v10"
	apperrors "github.com/phamvlap/shortly-api/internal/application/errors"
	pkgvalidate "github.com/phamvlap/shortly-api/pkg/validate"
)

// Struct validates a struct and converts validation failures into an AppError.
func Struct(s any) error {
	err := pkgvalidate.Struct(s)
	if err == nil {
		return nil
	}

	var ve validator.ValidationErrors

	// If the error is not a validation error, return a generic validation error
	if !errors.As(err, &ve) {
		return apperrors.ValidationError("validation failed", err)
	}

	// Convert the validation errors into a slice of FieldError
	details := make([]apperrors.FieldError, len(ve))
	for i, fe := range ve {
		details[i] = apperrors.FieldError{
			Field:   fe.Field(),
			Message: fe.Error(), // Use the default error message from the validator
		}
	}

	return apperrors.ValidationError("validation failed", err, details...)
}
