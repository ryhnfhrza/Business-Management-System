package customer

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	apperrors "business-management-saas/backend/pkg/errors"
)

func TestValidateCustomerInput(t *testing.T) {
	svc := NewService(nil, nil, nil)

	_, err := svc.Create(context.Background(), "biz-1", "usr-1", CreateCustomerRequest{
		Name: "   ",
	}, "127.0.0.1")
	require.Error(t, err)
	appErr, ok := apperrors.AsAppError(err)
	require.True(t, ok)
	assert.Equal(t, "VALIDATION_ERROR", appErr.Code)

	badEmail := "not-an-email"
	_, err = svc.Create(context.Background(), "biz-1", "usr-1", CreateCustomerRequest{
		Name:  "Budi",
		Email: &badEmail,
	}, "127.0.0.1")
	require.Error(t, err)
	appErr, ok = apperrors.AsAppError(err)
	require.True(t, ok)
	assert.Equal(t, "VALIDATION_ERROR", appErr.Code)
}
