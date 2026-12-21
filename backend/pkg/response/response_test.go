package response

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	apperrors "business-management-saas/backend/pkg/errors"
)

func TestSuccessResponse(t *testing.T) {
	rec := httptest.NewRecorder()
	Success(rec, http.StatusOK, "Operation successful", map[string]string{"key": "value"})

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "application/json; charset=utf-8", rec.Header().Get("Content-Type"))

	var body SuccessBody
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	assert.True(t, body.Success)
	assert.Equal(t, "Operation successful", body.Message)
}

func TestErrorResponse_AppError(t *testing.T) {
	rec := httptest.NewRecorder()
	err := apperrors.ValidationError("Validation failed", apperrors.FieldError{
		Field:   "selling_price",
		Message: "Must be >= 0",
	})

	Error(rec, err)

	assert.Equal(t, http.StatusBadRequest, rec.Code)

	var body ErrorBody
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	assert.False(t, body.Success)
	assert.Equal(t, "VALIDATION_ERROR", body.Error.Code)
	require.Len(t, body.Error.Details, 1)
	assert.Equal(t, "selling_price", body.Error.Details[0].Field)
}

func TestErrorResponse_UnknownErrorDefaultsTo500(t *testing.T) {
	rec := httptest.NewRecorder()
	Error(rec, errors.New("unexpected db error"))

	assert.Equal(t, http.StatusInternalServerError, rec.Code)

	var body ErrorBody
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	assert.False(t, body.Success)
	assert.Equal(t, "INTERNAL_SERVER_ERROR", body.Error.Code)
}
