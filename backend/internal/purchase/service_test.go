package purchase

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	apperrors "business-management-saas/backend/pkg/errors"
)

func TestPurchaseValidation(t *testing.T) {
	svc := NewService(nil, nil, nil)

	_, err := svc.Create(context.Background(), "biz-1", "usr-1", CreatePurchaseRequest{
		SupplierID:   "",
		PurchaseDate: "2026-12-15",
	}, "127.0.0.1")
	require.Error(t, err)
	appErr, ok := apperrors.AsAppError(err)
	require.True(t, ok)
	assert.Equal(t, "VALIDATION_ERROR", appErr.Code)

	_, err = svc.RecordPayment(context.Background(), "biz-1", "usr-1", "pur-1", RecordPaymentRequest{
		PaymentDate:   "2026-12-15",
		Amount:        0,
		PaymentMethod: "CASH",
	}, "127.0.0.1")
	require.Error(t, err)

	_, err = svc.RecordPayment(context.Background(), "biz-1", "usr-1", "pur-1", RecordPaymentRequest{
		PaymentDate:   "2026-12-15",
		Amount:        10000,
		PaymentMethod: "INVALID_METHOD",
	}, "127.0.0.1")
	require.Error(t, err)
}
