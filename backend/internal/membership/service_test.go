package membership

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	apperrors "business-management-saas/backend/pkg/errors"
)

func TestService_CreateCashier_ValidationWithoutDB(t *testing.T) {
	svc := NewService(nil, nil)

	tests := []struct {
		name       string
		req        CreateCashierRequest
		wantFields []string
	}{
		{
			name: "short name",
			req: CreateCashierRequest{
				Name:              "A",
				Email:             "kasir@example.com",
				TemporaryPassword: "Password123!",
				Role:              "CASHIER",
			},
			wantFields: []string{"name"},
		},
		{
			name: "invalid email",
			req: CreateCashierRequest{
				Name:              "Budi Kasir",
				Email:             "bad-email",
				TemporaryPassword: "Password123!",
				Role:              "CASHIER",
			},
			wantFields: []string{"email"},
		},
		{
			name: "weak temporary password",
			req: CreateCashierRequest{
				Name:              "Budi Kasir",
				Email:             "kasir@example.com",
				TemporaryPassword: "123",
				Role:              "CASHIER",
			},
			wantFields: []string{"temporary_password"},
		},
		{
			name: "cannot assign OWNER role via member onboarding",
			req: CreateCashierRequest{
				Name:              "Budi Kasir",
				Email:             "kasir@example.com",
				TemporaryPassword: "Password123!",
				Role:              "OWNER",
			},
			wantFields: []string{"role"},
		},
		{
			name: "unknown role rejected",
			req: CreateCashierRequest{
				Name:              "Budi Kasir",
				Email:             "kasir@example.com",
				TemporaryPassword: "Password123!",
				Role:              "SUPERADMIN",
			},
			wantFields: []string{"role"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := svc.CreateCashier(context.Background(), "biz-1", "owner-1", tc.req, "127.0.0.1")
			require.Error(t, err)
			appErr, ok := apperrors.AsAppError(err)
			require.True(t, ok)
			assert.Equal(t, "VALIDATION_ERROR", appErr.Code)
			require.Len(t, appErr.Details, len(tc.wantFields))
			for i, f := range tc.wantFields {
				assert.Equal(t, f, appErr.Details[i].Field)
			}
		})
	}
}
