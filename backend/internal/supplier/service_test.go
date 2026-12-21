package supplier

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	apperrors "business-management-saas/backend/pkg/errors"
)

func TestValidateSupplierInput(t *testing.T) {
	svc := NewService(nil, nil, nil)

	_, err := svc.Create(context.Background(), "biz-1", "usr-1", CreateSupplierRequest{
		Name: "",
	}, "127.0.0.1")
	require.Error(t, err)
	appErr, ok := apperrors.AsAppError(err)
	require.True(t, ok)
	assert.Equal(t, "VALIDATION_ERROR", appErr.Code)

	badEmail := "invalid@"
	_, err = svc.Create(context.Background(), "biz-1", "usr-1", CreateSupplierRequest{
		Name:  "PT Pemasok",
		Email: &badEmail,
	}, "127.0.0.1")
	require.Error(t, err)
	appErr, ok = apperrors.AsAppError(err)
	require.True(t, ok)
	assert.Equal(t, "VALIDATION_ERROR", appErr.Code)
}
