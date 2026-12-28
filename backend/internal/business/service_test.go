package business

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	apperrors "business-management-saas/backend/pkg/errors"
)

func TestService_Create_ValidationWithoutDB(t *testing.T) {
	svc := NewService(nil, nil)

	tests := []struct {
		name      string
		req       CreateBusinessRequest
		wantField string
	}{
		{
			name:      "name too short",
			req:       CreateBusinessRequest{Name: "A", Category: "Retail"},
			wantField: "name",
		},
		{
			name:      "empty category",
			req:       CreateBusinessRequest{Name: "Toko Baru", Category: "  "},
			wantField: "category",
		},
		{
			name:      "negative tax percentage",
			req:       CreateBusinessRequest{Name: "Toko Baru", Category: "Retail", TaxPercentage: "-1"},
			wantField: "tax_percentage",
		},
		{
			name:      "tax percentage over 100",
			req:       CreateBusinessRequest{Name: "Toko Baru", Category: "Retail", TaxPercentage: "101"},
			wantField: "tax_percentage",
		},
		{
			name:      "non-numeric tax percentage",
			req:       CreateBusinessRequest{Name: "Toko Baru", Category: "Retail", TaxPercentage: "abc"},
			wantField: "tax_percentage",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := svc.Create(context.Background(), "user-1", tc.req, "127.0.0.1")
			require.Error(t, err)
			appErr, ok := apperrors.AsAppError(err)
			require.True(t, ok)
			assert.Equal(t, "VALIDATION_ERROR", appErr.Code)
			require.NotEmpty(t, appErr.Details)
			assert.Equal(t, tc.wantField, appErr.Details[0].Field)
		})
	}
}
