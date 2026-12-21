//go:build integration

package tests

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"business-management-saas/backend/configs"
	"business-management-saas/backend/internal/app"
	"business-management-saas/backend/pkg/database"
	"business-management-saas/backend/pkg/security"
)

func setupPhase2TestServer(t *testing.T) (http.Handler, *sql.DB, func()) {
	t.Helper()
	cfg, err := configs.Load()
	require.NoError(t, err)

	ctx := context.Background()
	db, err := database.NewMySQL(ctx, cfg.MySQLDSN())
	require.NoError(t, err)

	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	router := app.NewRouter(cfg, db, log)

	cleanup := func() {
		_ = db.Close()
	}
	return router, db, cleanup
}

func doJSONReq(t *testing.T, router http.Handler, method, path string, body any, cookies []*http.Cookie, headers map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		require.NoError(t, json.NewEncoder(&buf).Encode(body))
	}

	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	for _, c := range cookies {
		req.AddCookie(c)
		if c.Name == "csrf_token" && (method == http.MethodPost || method == http.MethodPatch || method == http.MethodPut || method == http.MethodDelete) {
			if _, exists := headers["X-CSRF-Token"]; !exists {
				req.Header.Set("X-CSRF-Token", c.Value)
			}
		}
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func TestPhase2_Auth_TenantIsolation_RBAC_CashierOnboarding(t *testing.T) {
	router, db, cleanup := setupPhase2TestServer(t)
	defer cleanup()

	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	ownerAEmail := "ownera_" + suffix + "@example.com"
	ownerBEmail := "ownerb_" + suffix + "@example.com"
	cashierEmail := "cashier_" + suffix + "@example.com"

	// 1. Owner A 1-Step Atomic Registration
	regPayloadA := map[string]any{
		"name":                  "Owner A",
		"email":                 ownerAEmail,
		"password":              "Password123!",
		"password_confirmation": "Password123!",
		"business_name":         "Bisnis A " + suffix,
		"business_category":     "Retail",
	}
	recRegA := doJSONReq(t, router, http.MethodPost, "/api/v1/auth/register", regPayloadA, nil, nil)
	require.Equal(t, http.StatusCreated, recRegA.Code, recRegA.Body.String())

	cookiesA := recRegA.Result().Cookies()
	require.NotEmpty(t, cookiesA)

	var regRespA struct {
		Success bool `json:"success"`
		Data    struct {
			User struct {
				ID    string `json:"id"`
				Email string `json:"email"`
			} `json:"user"`
			ActiveBusinessID string `json:"active_business_id"`
			CSRFToken        string `json:"csrf_token"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recRegA.Body.Bytes(), &regRespA))
	bizAID := regRespA.Data.ActiveBusinessID
	require.NotEmpty(t, bizAID)
	assert.NotContains(t, recRegA.Body.String(), "Password123!")

	// Verify DB state for atomic creation & Argon2id hash
	var storedHash string
	err := db.QueryRow("SELECT password_hash FROM users WHERE id = ?", regRespA.Data.User.ID).Scan(&storedHash)
	require.NoError(t, err)
	assert.True(t, strings.HasPrefix(storedHash, "$argon2id$"))

	var storeCount int
	require.NoError(t, db.QueryRow("SELECT COUNT(*) FROM stores WHERE business_id = ? AND is_primary = TRUE", bizAID).Scan(&storeCount))
	assert.Equal(t, 1, storeCount)

	// 2. Duplicate Email Registration Rejected
	recDup := doJSONReq(t, router, http.MethodPost, "/api/v1/auth/register", regPayloadA, nil, nil)
	assert.Equal(t, http.StatusConflict, recDup.Code)

	// 3. CSRF Protection Check (POST without CSRF token rejected)
	recNoCSRF := doJSONReq(t, router, http.MethodPost, "/api/v1/businesses/"+bizAID+"/members", map[string]any{
		"name":               "Bad",
		"email":              "bad@example.com",
		"temporary_password": "Password123!",
	}, []*http.Cookie{cookiesA[0]}, map[string]string{"X-Business-ID": bizAID})
	assert.Equal(t, http.StatusForbidden, recNoCSRF.Code)

	// 4. Register Owner B (Second Tenant)
	recRegB := doJSONReq(t, router, http.MethodPost, "/api/v1/auth/register", map[string]any{
		"name":                  "Owner B",
		"email":                 ownerBEmail,
		"password":              "Password123!",
		"password_confirmation": "Password123!",
		"business_name":         "Bisnis B " + suffix,
		"business_category":     "F&B",
	}, nil, nil)
	require.Equal(t, http.StatusCreated, recRegB.Code)
	var regRespB struct {
		Data struct {
			ActiveBusinessID string `json:"active_business_id"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recRegB.Body.Bytes(), &regRespB))
	bizBID := regRespB.Data.ActiveBusinessID

	// 5. Tenant Isolation: Owner A cannot read or update Business B even by changing X-Business-ID
	recCrossRead := doJSONReq(t, router, http.MethodGet, "/api/v1/businesses/"+bizBID, nil, cookiesA, map[string]string{"X-Business-ID": bizBID})
	assert.Equal(t, http.StatusForbidden, recCrossRead.Code)

	recCrossUpdate := doJSONReq(t, router, http.MethodPatch, "/api/v1/businesses/"+bizBID, map[string]any{
		"name":           "Hacked B",
		"category":       "Retail",
		"tax_percentage": "11.00",
	}, cookiesA, map[string]string{"X-Business-ID": bizBID})
	assert.Equal(t, http.StatusForbidden, recCrossUpdate.Code)

	// 6. Cashier Onboarding by Owner A
	recCashierCreate := doJSONReq(t, router, http.MethodPost, "/api/v1/businesses/"+bizAID+"/members", map[string]any{
		"name":               "Siti Cashier",
		"email":              cashierEmail,
		"temporary_password": "TempPass123!",
	}, cookiesA, map[string]string{"X-Business-ID": bizAID})
	require.Equal(t, http.StatusCreated, recCashierCreate.Code, recCashierCreate.Body.String())

	// Verify audit_logs recorded MEMBER_CREATED
	var auditCount int
	require.NoError(t, db.QueryRow("SELECT COUNT(*) FROM audit_logs WHERE business_id = ? AND action = 'MEMBER_CREATED'", bizAID).Scan(&auditCount))
	assert.Equal(t, 1, auditCount)

	// 7. Wrong password login rejected
	recBadLogin := doJSONReq(t, router, http.MethodPost, "/api/v1/auth/login", map[string]any{
		"email":    cashierEmail,
		"password": "WrongPassword!",
	}, nil, nil)
	assert.Equal(t, http.StatusUnauthorized, recBadLogin.Code)

	// 8. Cashier first login -> must_change_password = true -> blocked from operational endpoints
	recCashierLogin := doJSONReq(t, router, http.MethodPost, "/api/v1/auth/login", map[string]any{
		"email":    cashierEmail,
		"password": "TempPass123!",
	}, nil, nil)
	require.Equal(t, http.StatusOK, recCashierLogin.Code)
	cashierCookies := recCashierLogin.Result().Cookies()

	recBlocked := doJSONReq(t, router, http.MethodGet, "/api/v1/stores", nil, cashierCookies, map[string]string{"X-Business-ID": bizAID})
	assert.Equal(t, http.StatusForbidden, recBlocked.Code)
	assert.Contains(t, recBlocked.Body.String(), "PASSWORD_CHANGE_REQUIRED")

	// 9. Cashier changes password -> must_change_password becomes false
	recChPwd := doJSONReq(t, router, http.MethodPost, "/api/v1/auth/change-password", map[string]any{
		"old_password":              "TempPass123!",
		"new_password":              "NewCashierPass123!",
		"new_password_confirmation": "NewCashierPass123!",
	}, cashierCookies, nil)
	require.Equal(t, http.StatusOK, recChPwd.Code, recChPwd.Body.String())

	// 10. Cashier can now access permitted endpoints (GET /stores), but NOT Owner-only endpoints
	recStoresOK := doJSONReq(t, router, http.MethodGet, "/api/v1/stores", nil, cashierCookies, map[string]string{"X-Business-ID": bizAID})
	assert.Equal(t, http.StatusOK, recStoresOK.Code)

	recCashierForbidden := doJSONReq(t, router, http.MethodPatch, "/api/v1/businesses/"+bizAID, map[string]any{
		"name":           "Hack",
		"category":       "Retail",
		"tax_percentage": "0.00",
	}, cashierCookies, map[string]string{"X-Business-ID": bizAID})
	assert.Equal(t, http.StatusForbidden, recCashierForbidden.Code)

	// 11. Logout revokes session and subsequent request is rejected
	recLogout := doJSONReq(t, router, http.MethodPost, "/api/v1/auth/logout", nil, cashierCookies, nil)
	require.Equal(t, http.StatusOK, recLogout.Code)

	recAfterLogout := doJSONReq(t, router, http.MethodGet, "/api/v1/auth/me", nil, cashierCookies, nil)
	assert.Equal(t, http.StatusUnauthorized, recAfterLogout.Code)

	// 12. Expired session rejected
	var sessionCookieVal string
	for _, c := range cookiesA {
		if c.Name == "session_id" {
			sessionCookieVal = c.Value
		}
	}
	_, err = db.Exec("UPDATE sessions SET expires_at = ? WHERE token_hash = ?", time.Now().UTC().Add(-1*time.Hour), security.HashToken(sessionCookieVal))
	require.NoError(t, err)

	recExpired := doJSONReq(t, router, http.MethodGet, "/api/v1/auth/me", nil, cookiesA, nil)
	assert.Equal(t, http.StatusUnauthorized, recExpired.Code)
}
