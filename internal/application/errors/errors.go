package errors

import "net/http"

type AppError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Status  int    `json:"-"`
	Err     error  `json:"-"`
}

func (e *AppError) Error() string {
	return e.Message
}

func NewAppError(code string, message string, status int, err error) *AppError {
	return &AppError{
		Code:    code,
		Message: message,
		Status:  status,
		Err:     err,
	}
}

func NotFoundError(message string, err error) *AppError {
	return NewAppError("not_found", message, http.StatusNotFound, err)
}

func BadRequestError(message string, err error) *AppError {
	return NewAppError("bad_request", message, http.StatusBadRequest, err)
}

func UnauthorizedError(message string, err error) *AppError {
	return NewAppError("unauthorized", message, http.StatusUnauthorized, err)
}

func ForbiddenError(message string, err error) *AppError {
	return NewAppError("forbidden", message, http.StatusForbidden, err)
}

func ConflictError(message string, err error) *AppError {
	return NewAppError("conflict", message, http.StatusConflict, err)
}
