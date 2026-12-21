package apperrors

import (
	"errors"
	"net/http"
)

// FieldError represents a single field validation error.
type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// AppError represents a structured application error mapped to HTTP responses.
type AppError struct {
	HTTPStatus int          `json:"-"`
	Code       string       `json:"code"`
	Message    string       `json:"message"`
	Details    []FieldError `json:"details,omitempty"`
	Err        error        `json:"-"`
}

func (e *AppError) Error() string {
	if e.Err != nil {
		return e.Message + ": " + e.Err.Error()
	}
	return e.Message
}

func (e *AppError) Unwrap() error {
	return e.Err
}

// New creates a new AppError.
func New(status int, code, message string, details ...FieldError) *AppError {
	return &AppError{
		HTTPStatus: status,
		Code:       code,
		Message:    message,
		Details:    details,
	}
}

// Wrap wraps an underlying error into an AppError.
func Wrap(status int, code, message string, err error) *AppError {
	return &AppError{
		HTTPStatus: status,
		Code:       code,
		Message:    message,
		Err:        err,
	}
}

// AsAppError extracts an AppError from err if present.
func AsAppError(err error) (*AppError, bool) {
	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr, true
	}
	return nil, false
}

// Common constructors aligned with API_SPECIFICATION.md.
func ValidationError(message string, details ...FieldError) *AppError {
	return New(http.StatusBadRequest, "VALIDATION_ERROR", message, details...)
}

func NotFound(message string) *AppError {
	return New(http.StatusNotFound, "RESOURCE_NOT_FOUND", message)
}

func InternalError(err error) *AppError {
	return Wrap(http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "An internal server error occurred", err)
}
