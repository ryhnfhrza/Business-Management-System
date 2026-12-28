package apperrors

import (
	"errors"
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAppError_ConstructorsAndMethods(t *testing.T) {
	t.Run("New sets status, code, message, and details", func(t *testing.T) {
		err := New(http.StatusConflict, "DUPLICATE_RESOURCE", "Email already exists", FieldError{
			Field:   "email",
			Message: "already registered",
		})
		assert.Equal(t, http.StatusConflict, err.HTTPStatus)
		assert.Equal(t, "DUPLICATE_RESOURCE", err.Code)
		assert.Equal(t, "Email already exists", err.Message)
		require.Len(t, err.Details, 1)
		assert.Equal(t, "email", err.Details[0].Field)
		assert.Equal(t, "Email already exists", err.Error())
		assert.Nil(t, err.Unwrap())
	})

	t.Run("Wrap preserves underlying error and formats Error()", func(t *testing.T) {
		root := errors.New("connection refused")
		err := Wrap(http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "Database failure", root)
		assert.Equal(t, "Database failure: connection refused", err.Error())
		assert.ErrorIs(t, err, root)
		assert.Equal(t, root, err.Unwrap())
	})

	t.Run("AsAppError extracts wrapped AppError and rejects plain errors", func(t *testing.T) {
		appErr := NotFound("Product not found")
		wrapped := fmt.Errorf("lookup failed: %w", appErr)

		extracted, ok := AsAppError(wrapped)
		require.True(t, ok)
		assert.Equal(t, http.StatusNotFound, extracted.HTTPStatus)
		assert.Equal(t, "RESOURCE_NOT_FOUND", extracted.Code)

		plain, ok := AsAppError(errors.New("plain error"))
		assert.False(t, ok)
		assert.Nil(t, plain)
	})

	t.Run("ValidationError and InternalError align with API contract", func(t *testing.T) {
		valErr := ValidationError("Invalid input", FieldError{Field: "name", Message: "required"})
		assert.Equal(t, http.StatusBadRequest, valErr.HTTPStatus)
		assert.Equal(t, "VALIDATION_ERROR", valErr.Code)
		require.Len(t, valErr.Details, 1)

		root := errors.New("sql: sensitive query detail")
		intErr := InternalError(root)
		assert.Equal(t, http.StatusInternalServerError, intErr.HTTPStatus)
		assert.Equal(t, "INTERNAL_SERVER_ERROR", intErr.Code)
		// Public Message must NOT leak internal SQL error details.
		assert.Equal(t, "An internal server error occurred", intErr.Message)
		assert.NotContains(t, intErr.Message, "sensitive")
		assert.ErrorIs(t, intErr, root)
	})
}
