package response

import (
	"encoding/json"
	"net/http"

	apperrors "business-management-saas/backend/pkg/errors"
)

// SuccessBody is the standard API success envelope.
type SuccessBody struct {
	Success bool   `json:"success"`
	Message string `json:"message,omitempty"`
	Data    any    `json:"data,omitempty"`
}

// ErrorPayload is the nested error object in ErrorBody.
type ErrorPayload struct {
	Code    string                 `json:"code"`
	Details []apperrors.FieldError `json:"details,omitempty"`
}

// ErrorBody is the standard API error envelope.
type ErrorBody struct {
	Success bool         `json:"success"`
	Message string       `json:"message"`
	Error   ErrorPayload `json:"error"`
}

// JSON writes a JSON response with the given HTTP status code.
func JSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

// Success writes a standard success JSON response.
func Success(w http.ResponseWriter, status int, message string, data any) {
	JSON(w, status, SuccessBody{
		Success: true,
		Message: message,
		Data:    data,
	})
}

// PaginationMeta contains pagination metadata for list endpoints.
type PaginationMeta struct {
	Page       int   `json:"page"`
	Limit      int   `json:"limit"`
	Total      int64 `json:"total"`
	TotalPages int64 `json:"total_pages"`
}

// PaginatedBody is the standard API paginated list envelope.
type PaginatedBody struct {
	Success bool           `json:"success"`
	Data    any            `json:"data"`
	Meta    PaginationMeta `json:"meta"`
}

// Paginated writes a standard paginated JSON response.
func Paginated(w http.ResponseWriter, status int, data any, page, limit int, total int64) {
	totalPages := int64(0)
	if limit > 0 {
		totalPages = (total + int64(limit) - 1) / int64(limit)
	}
	JSON(w, status, PaginatedBody{
		Success: true,
		Data:    data,
		Meta: PaginationMeta{
			Page:       page,
			Limit:      limit,
			Total:      total,
			TotalPages: totalPages,
		},
	})
}
func Error(w http.ResponseWriter, err error) {
	appErr, ok := apperrors.AsAppError(err)
	if !ok {
		appErr = apperrors.InternalError(err)
	}

	JSON(w, appErr.HTTPStatus, ErrorBody{
		Success: false,
		Message: appErr.Message,
		Error: ErrorPayload{
			Code:    appErr.Code,
			Details: appErr.Details,
		},
	})
}
