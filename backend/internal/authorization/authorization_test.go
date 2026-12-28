package authorization

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	apperrors "business-management-saas/backend/pkg/errors"
	"business-management-saas/backend/pkg/response"
)

func TestContextHelpers(t *testing.T) {
	ctx := context.Background()

	_, ok := GetAuthContext(ctx)
	assert.False(t, ok)
	_, ok = GetTenantContext(ctx)
	assert.False(t, ok)

	ac := AuthContext{UserID: "u-1", SessionID: "s-1", MustChangePassword: true}
	ctx = WithAuthContext(ctx, ac)
	gotAC, ok := GetAuthContext(ctx)
	require.True(t, ok)
	assert.Equal(t, ac, gotAC)

	tc := TenantContext{
		BusinessID:   "b-1",
		MembershipID: "m-1",
		RoleName:     RoleCashier,
		Permissions:  map[string]bool{"pos.create": true, "finance.view": false},
	}
	ctx = WithTenantContext(ctx, tc)
	gotTC, ok := GetTenantContext(ctx)
	require.True(t, ok)
	assert.Equal(t, "b-1", gotTC.BusinessID)
	assert.True(t, gotTC.HasPermission("pos.create"))
	assert.False(t, gotTC.HasPermission("finance.view"))
	assert.False(t, gotTC.HasPermission("unknown.perm"))
}

func TestRolePermissionsMatrix(t *testing.T) {
	t.Run("CASHIER has POS permissions but no financial/admin permissions", func(t *testing.T) {
		assert.True(t, CashierPermissions["pos.create"])
		assert.True(t, CashierPermissions["shift.manage"])
		assert.True(t, CashierPermissions["customer.create"])
		assert.False(t, CashierPermissions["finance.view"])
		assert.False(t, CashierPermissions["transaction.void"])
		assert.False(t, CashierPermissions["report.view"])
		assert.False(t, CashierPermissions["member.manage"])
		assert.False(t, CashierPermissions["store.manage"])
	})

	t.Run("WAREHOUSE has inventory/purchase/transfer/batch permissions without finance/POS", func(t *testing.T) {
		assert.True(t, WarehousePermissions["inventory.stock_in"])
		assert.True(t, WarehousePermissions["inventory.adjust"])
		assert.True(t, WarehousePermissions["purchase.receive"])
		assert.True(t, WarehousePermissions["transfer.manage"])
		assert.True(t, WarehousePermissions["batch.manage"])
		assert.False(t, WarehousePermissions["pos.create"])
		assert.False(t, WarehousePermissions["finance.view"])
	})

	t.Run("FINANCE has finance/budget/account/report permissions without inventory adjust", func(t *testing.T) {
		assert.True(t, FinancePermissions["finance.view"])
		assert.True(t, FinancePermissions["account.manage"])
		assert.True(t, FinancePermissions["budget.manage"])
		assert.True(t, FinancePermissions["report.view"])
		assert.True(t, FinancePermissions["purchase.pay"])
		assert.False(t, FinancePermissions["inventory.adjust"])
		assert.False(t, FinancePermissions["pos.create"])
	})

	t.Run("STORE_MANAGER has operational branch permissions", func(t *testing.T) {
		assert.True(t, StoreManagerPermissions["transaction.void"])
		assert.True(t, StoreManagerPermissions["dashboard.view"])
		assert.True(t, StoreManagerPermissions["report.view"])
		assert.True(t, StoreManagerPermissions["inventory.adjust"])
	})
}

func TestMiddleware_GuardsWithoutDB(t *testing.T) {
	mw := NewMiddleware(nil)
	okHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	t.Run("Authenticate rejects missing session cookie with 401 UNAUTHORIZED", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
		rec := httptest.NewRecorder()
		mw.Authenticate(okHandler).ServeHTTP(rec, req)

		assert.Equal(t, http.StatusUnauthorized, rec.Code)
		var body response.ErrorBody
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
		assert.False(t, body.Success)
		assert.Equal(t, "UNAUTHORIZED", body.Error.Code)
	})

	t.Run("Authenticate rejects empty session cookie", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
		req.AddCookie(&http.Cookie{Name: SessionCookieName, Value: ""})
		rec := httptest.NewRecorder()
		mw.Authenticate(okHandler).ServeHTTP(rec, req)

		assert.Equal(t, http.StatusUnauthorized, rec.Code)
	})

	t.Run("RequirePasswordChanged blocks when MustChangePassword is true", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/products", nil)
		ctx := WithAuthContext(req.Context(), AuthContext{UserID: "u1", MustChangePassword: true})
		rec := httptest.NewRecorder()

		mw.RequirePasswordChanged(okHandler).ServeHTTP(rec, req.WithContext(ctx))
		assert.Equal(t, http.StatusForbidden, rec.Code)

		var body response.ErrorBody
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
		assert.Equal(t, "PASSWORD_CHANGE_REQUIRED", body.Error.Code)
	})

	t.Run("RequirePasswordChanged allows when MustChangePassword is false", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/products", nil)
		ctx := WithAuthContext(req.Context(), AuthContext{UserID: "u1", MustChangePassword: false})
		rec := httptest.NewRecorder()

		mw.RequirePasswordChanged(okHandler).ServeHTTP(rec, req.WithContext(ctx))
		assert.Equal(t, http.StatusOK, rec.Code)
	})

	t.Run("RequireTenant rejects missing X-Business-ID header with 400 VALIDATION_ERROR", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/products", nil)
		ctx := WithAuthContext(req.Context(), AuthContext{UserID: "u1"})
		rec := httptest.NewRecorder()

		mw.RequireTenant(okHandler).ServeHTTP(rec, req.WithContext(ctx))
		assert.Equal(t, http.StatusBadRequest, rec.Code)

		var body response.ErrorBody
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
		assert.Equal(t, "VALIDATION_ERROR", body.Error.Code)
	})

	t.Run("RequirePermission enforces missing tenant context and missing permission", func(t *testing.T) {
		reqNoTenant := httptest.NewRequest(http.MethodPost, "/api/v1/products", nil)
		recNoTenant := httptest.NewRecorder()
		mw.RequirePermission("product.create")(okHandler).ServeHTTP(recNoTenant, reqNoTenant)
		assert.Equal(t, http.StatusForbidden, recNoTenant.Code)

		reqDenied := httptest.NewRequest(http.MethodPost, "/api/v1/products", nil)
		ctxDenied := WithTenantContext(reqDenied.Context(), TenantContext{
			BusinessID:  "b1",
			RoleName:    RoleCashier,
			Permissions: map[string]bool{"pos.create": true},
		})
		recDenied := httptest.NewRecorder()
		mw.RequirePermission("product.create")(okHandler).ServeHTTP(recDenied, reqDenied.WithContext(ctxDenied))
		assert.Equal(t, http.StatusForbidden, recDenied.Code)

		var body response.ErrorBody
		require.NoError(t, json.Unmarshal(recDenied.Body.Bytes(), &body))
		assert.Equal(t, "FORBIDDEN", body.Error.Code)

		reqAllowed := httptest.NewRequest(http.MethodPost, "/api/v1/pos/checkout", nil)
		recAllowed := httptest.NewRecorder()
		mw.RequirePermission("pos.create")(okHandler).ServeHTTP(recAllowed, reqAllowed.WithContext(ctxDenied))
		assert.Equal(t, http.StatusOK, recAllowed.Code)
	})
}

type stubDBTX struct {
	queryRowFn func(ctx context.Context, query string, args ...interface{}) *sql.Row
}

func (s *stubDBTX) ExecContext(ctx context.Context, query string, args ...interface{}) (sql.Result, error) {
	return nil, nil
}
func (s *stubDBTX) PrepareContext(ctx context.Context, query string) (*sql.Stmt, error) {
	return nil, nil
}
func (s *stubDBTX) QueryContext(ctx context.Context, query string, args ...interface{}) (*sql.Rows, error) {
	return nil, nil
}
func (s *stubDBTX) QueryRowContext(ctx context.Context, query string, args ...interface{}) *sql.Row {
	return s.queryRowFn(ctx, query, args...)
}

func TestResolveOptionalStoreFilter_OwnerAndFinanceAllStores(t *testing.T) {
	for _, role := range []string{RoleOwner, RoleFinance} {
		for _, reqStore := range []string{"", "ALL", "all", "  "} {
			f, err := ResolveOptionalStoreFilter(context.Background(), &stubDBTX{}, "b1", "u1", role, reqStore)
			require.NoError(t, err)
			assert.False(t, f.Valid, "expected NULL store filter for role=%s req=%q", role, reqStore)
		}
	}

	// Sanity check error type reference
	_ = apperrors.NotFound("unused")
}
