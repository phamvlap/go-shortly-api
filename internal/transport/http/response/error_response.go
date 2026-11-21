package response

import apperrors "github.com/phamvlap/shortly-api/internal/application/errors"

type FieldErrorResponse struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

type ErrorResponse struct {
	Code    string               `json:"code"`
	Message string               `json:"message"`
	Details []FieldErrorResponse `json:"details,omitempty"`
}

func ToFieldErrorResponse(fieldError ...apperrors.FieldError) []FieldErrorResponse {
	fieldErrors := make([]FieldErrorResponse, len(fieldError))
	for i, fe := range fieldError {
		fieldErrors[i] = FieldErrorResponse{
			Field:   fe.Field,
			Message: fe.Message,
		}
	}
	return fieldErrors
}
