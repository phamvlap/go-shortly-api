package apperrors

type Kind uint8

const (
	KindInternal Kind = iota
	KindNotFound
	KindValidation
	KindBadRequest
	KindUnauthorized
	KindForbidden
	KindConflict
)

type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

type AppError struct {
	Kind    Kind
	Code    string
	Message string
	Err     error
	Details []FieldError
}

func (e *AppError) Error() string {
	if e.Message != "" {
		return e.Message
	}
	if e.Err != nil {
		return e.Err.Error()
	}
	return "unknown error"
}

func (e *AppError) Unwrap() error {
	return e.Err
}

func NewAppError(kind Kind, code string, message string, err error, details ...FieldError) *AppError {
	return &AppError{
		Kind:    kind,
		Code:    code,
		Message: message,
		Err:     err,
		Details: details,
	}
}

func NotFoundError(code string, message string, err error) *AppError {
	return NewAppError(KindNotFound, code, message, err)
}

func UnauthorizedError(code string, message string, err error) *AppError {
	return NewAppError(KindUnauthorized, code, message, err)
}

func ForbiddenError(code string, message string, err error) *AppError {
	return NewAppError(KindForbidden, code, message, err)
}

func ValidationError(message string, err error, details ...FieldError) *AppError {
	return NewAppError(KindValidation, "validation_failed", message, err, details...)
}

func ConflictError(code string, message string, err error) *AppError {
	return NewAppError(KindConflict, code, message, err)
}

func InternalError(message string, err error) *AppError {
	return NewAppError(KindInternal, "internal_error", message, err)
}
