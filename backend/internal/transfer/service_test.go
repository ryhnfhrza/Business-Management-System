package transfer

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	apperrors "business-management-saas/backend/pkg/errors"
)

func TestCreateTransferValidation(t *testing.T) {
	svc := NewService(nil, nil, nil)

	_, err := svc.Create(context.Background(), "biz-1", "usr-1", CreateTransferRequest{
		FromStoreID:  "store-1",
		ToStoreID:    "store-1",
		TransferDate: "2026-12-16",
		Items:        []TransferItemInput{{ProductID: "p-1", Quantity: "5"}},
	}, "127.0.0.1")
	require.Error(t, err)
	appErr, ok := apperrors.AsAppError(err)
	require.True(t, ok)
	assert.Equal(t, "VALIDATION_ERROR", appErr.Code)

	_, err = svc.Create(context.Background(), "biz-1", "usr-1", CreateTransferRequest{
		FromStoreID:  "store-1",
		ToStoreID:    "store-2",
		TransferDate: "2026-12-16",
		Items:        nil,
	}, "127.0.0.1")
	require.Error(t, err)
}
