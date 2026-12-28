package enterprise

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"business-management-saas/backend/internal/authorization"
	apperrors "business-management-saas/backend/pkg/errors"
)

func TestEnterpriseService_ValidationWithoutDB(t *testing.T) {
	svc := NewService(nil, nil)

	t.Run("CreateAccount validates name, account number, type, and negative balance", func(t *testing.T) {
		tests := []struct {
			name    string
			req     CreateCashAccountRequest
			wantMsg string
		}{
			{
				name:    "name too short",
				req:     CreateCashAccountRequest{Name: "A", AccountType: "CASH"},
				wantMsg: "Nama akun",
			},
			{
				name:    "account number over 80 chars",
				req:     CreateCashAccountRequest{Name: "BCA Utama", AccountType: "BANK", AccountNumber: strings.Repeat("1", 81)},
				wantMsg: "Nomor rekening",
			},
			{
				name:    "invalid account type",
				req:     CreateCashAccountRequest{Name: "Dompet", AccountType: "CRYPTO"},
				wantMsg: "Tipe akun",
			},
			{
				name:    "negative opening balance",
				req:     CreateCashAccountRequest{Name: "Kas Kecil", AccountType: "CASH", OpeningBalance: -5000},
				wantMsg: "Saldo awal",
			},
		}

		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				_, err := svc.CreateAccount(context.Background(), "biz-1", "u-1", tc.req, "127.0.0.1")
				require.Error(t, err)
				appErr, ok := apperrors.AsAppError(err)
				require.True(t, ok)
				assert.Equal(t, "VALIDATION_ERROR", appErr.Code)
				assert.Contains(t, appErr.Message, tc.wantMsg)
			})
		}
	})

	t.Run("ListBudgets rejects invalid month format", func(t *testing.T) {
		_, err := svc.ListBudgets(context.Background(), "biz-1", "2026-13", "")
		require.Error(t, err)
		appErr, ok := apperrors.AsAppError(err)
		require.True(t, ok)
		assert.Equal(t, "VALIDATION_ERROR", appErr.Code)
	})
}

func TestEnterpriseHandler_InvalidJSONRequests(t *testing.T) {
	h := NewHandler(NewService(nil, nil))
	ctx := authorization.WithTenantContext(context.Background(), authorization.TenantContext{
		BusinessID: "biz-1",
		RoleName:   authorization.RoleOwner,
	})
	ctx = authorization.WithAuthContext(ctx, authorization.AuthContext{UserID: "u-1"})

	endpoints := []struct {
		name    string
		handler func(http.ResponseWriter, *http.Request)
		path    string
	}{
		{"CreateAccount", h.CreateAccount, "/api/v1/cash-accounts"},
		{"TransferAccounts", h.TransferAccounts, "/api/v1/cash-accounts/transfer"},
		{"UpsertBudget", h.UpsertBudget, "/api/v1/budgets"},
		{"OpenShift", h.OpenShift, "/api/v1/shifts/open"},
		{"CreatePromotion", h.CreatePromotion, "/api/v1/promotions"},
	}

	for _, ep := range endpoints {
		t.Run(ep.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, ep.path, strings.NewReader("{bad-json"))
			rec := httptest.NewRecorder()
			ep.handler(rec, req.WithContext(ctx))
			assert.Equal(t, http.StatusBadRequest, rec.Code)
		})
	}
}
