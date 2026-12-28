//go:build integration

package tests

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"business-management-saas/backend/pkg/logger"
	"business-management-saas/backend/pkg/middleware"
)

type syncLogBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *syncLogBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *syncLogBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

func (b *syncLogBuffer) Reset() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.buf.Reset()
}

func TestSecurityPriority2_SecurityEventLogging(t *testing.T) {
	router, _, cleanup := setupPhase2TestServer(t)
	defer cleanup()

	var logBuf syncLogBuffer
	prevLog := logger.GetDefaultSecurityLogger()
	logger.SetDefaultSecurityLogger(slog.New(slog.NewJSONHandler(&logBuf, nil)))
	logger.ResetSecurityEventFloodControl()
	defer logger.SetDefaultSecurityLogger(prevLog)

	// Register Business A & B
	bizA, cookiesA := registerTestOwner(t, router, "secp2_a")
	bizB, _ := registerTestOwner(t, router, "secp2_b")
	headersA := map[string]string{"X-Business-ID": bizA}
	headersB := map[string]string{"X-Business-ID": bizB}

	// Create a cashier for permission-denied test
	cashierEmail := fmt.Sprintf("secp2_cashier_%d@example.com", time.Now().UnixNano())
	tempPwd := "TempSecretPass123!"
	newPwd := "NewSecretPass456!"
	require.Equal(t, http.StatusCreated, doJSONReq(t, router, http.MethodPost, "/api/v1/businesses/"+bizA+"/members", map[string]any{
		"name": "Cashier P2", "email": cashierEmail, "temporary_password": tempPwd,
	}, cookiesA, headersA).Code)

	t.Run("LoginFailed_And_Success_And_PasswordChange_Logged_Without_Secrets", func(t *testing.T) {
		logBuf.Reset()
		wrongPwd := "WrongSecretPwd999!"
		recFail := doJSONReq(t, router, http.MethodPost, "/api/v1/auth/login", map[string]any{
			"email": cashierEmail, "password": wrongPwd,
		}, nil, nil)
		require.Equal(t, http.StatusUnauthorized, recFail.Code)
		logs := logBuf.String()
		assert.Contains(t, logs, `"event_type":"LOGIN_FAILED"`)
		assert.NotContains(t, logs, wrongPwd)

		logBuf.Reset()
		recOK := doJSONReq(t, router, http.MethodPost, "/api/v1/auth/login", map[string]any{
			"email": cashierEmail, "password": tempPwd,
		}, nil, nil)
		require.Equal(t, http.StatusOK, recOK.Code)
		cashierCookies := recOK.Result().Cookies()
		logs = logBuf.String()
		assert.Contains(t, logs, `"event_type":"LOGIN_SUCCESS"`)
		assert.NotContains(t, logs, tempPwd)
		for _, c := range cashierCookies {
			assert.NotContains(t, logs, c.Value)
		}

		// Password change
		logBuf.Reset()
		recChg := doJSONReq(t, router, http.MethodPost, "/api/v1/auth/change-password", map[string]any{
			"old_password": tempPwd, "new_password": newPwd, "new_password_confirmation": newPwd,
		}, cashierCookies, nil)
		require.Equal(t, http.StatusOK, recChg.Code)
		logs = logBuf.String()
		assert.Contains(t, logs, `"event_type":"PASSWORD_CHANGE"`)
		assert.NotContains(t, logs, tempPwd)
		assert.NotContains(t, logs, newPwd)

		// Access denied (Cashier creating store) -> ACCESS_DENIED & INVALID_ROLE_ACCESS
		logBuf.Reset()
		recDenied := doJSONReq(t, router, http.MethodPost, "/api/v1/stores", map[string]any{
			"name": "Illegal Store", "code": "ILL-01",
		}, cashierCookies, headersA)
		require.Equal(t, http.StatusForbidden, recDenied.Code)
		logs = logBuf.String()
		assert.Contains(t, logs, `"event_type":"ACCESS_DENIED"`)
		assert.Contains(t, logs, `"event_type":"INVALID_ROLE_ACCESS"`)

		// Logout
		logBuf.Reset()
		recOut := doJSONReq(t, router, http.MethodPost, "/api/v1/auth/logout", nil, cashierCookies, nil)
		require.Equal(t, http.StatusOK, recOut.Code)
		assert.Contains(t, logBuf.String(), `"event_type":"LOGOUT"`)
	})

	t.Run("CrossTenant_And_CSRFRejected_Logged", func(t *testing.T) {
		logBuf.Reset()
		recCross := doJSONReq(t, router, http.MethodGet, "/api/v1/stores", nil, cookiesA, headersB)
		require.Equal(t, http.StatusForbidden, recCross.Code)
		assert.Contains(t, logBuf.String(), `"event_type":"CROSS_TENANT_ACCESS_ATTEMPT"`)

		logBuf.Reset()
		req := httptest.NewRequest(http.MethodPost, "/api/v1/stores", strings.NewReader(`{"name":"NoCSRF","code":"NC-1"}`))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Business-ID", bizA)
		for _, c := range cookiesA {
			if c.Name != middleware.CSRFCookieName {
				req.AddCookie(c)
			}
		}
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		require.Equal(t, http.StatusForbidden, rec.Code)
		assert.Contains(t, logBuf.String(), `"event_type":"CSRF_REJECTED"`)
	})
}

func TestSecurityPriority2_LoginRateLimiting_HTTP(t *testing.T) {
	router, _, cleanup := setupPhase2TestServer(t)
	defer cleanup()

	var logBuf syncLogBuffer
	prevLog := logger.GetDefaultSecurityLogger()
	logger.SetDefaultSecurityLogger(slog.New(slog.NewJSONHandler(&logBuf, nil)))
	logger.ResetSecurityEventFloodControl()
	defer logger.SetDefaultSecurityLogger(prevLog)

	// Register one real user so we can test existing vs non-existing account enumeration
	realEmail := fmt.Sprintf("ratelimit_user_%d@example.com", time.Now().UnixNano())
	recReg := doJSONReq(t, router, http.MethodPost, "/api/v1/auth/register", map[string]any{
		"business_name":         "RateLimit Biz",
		"business_category":     "RETAIL",
		"name":                  "Owner RL",
		"email":                 realEmail,
		"password":              "ValidPassword123!",
		"password_confirmation": "ValidPassword123!",
	}, nil, nil)
	require.Equal(t, http.StatusCreated, recReg.Code)

	t.Run("PerAccountLimit_And_NoEnumeration", func(t *testing.T) {
		nonExistentEmail := fmt.Sprintf("nobody_%d@example.com", time.Now().UnixNano())
		ip := "203.0.113.10:12345"

		var bodyReal, bodyFake string
		for i := 0; i < 5; i++ {
			req1 := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(fmt.Sprintf(`{"email":%q,"password":"wrong"}`, realEmail)))
			req1.Header.Set("Content-Type", "application/json")
			req1.RemoteAddr = ip
			rec1 := httptest.NewRecorder()
			router.ServeHTTP(rec1, req1)
			require.Equal(t, http.StatusUnauthorized, rec1.Code)
			bodyReal = rec1.Body.String()

			req2 := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(fmt.Sprintf(`{"email":%q,"password":"wrong"}`, nonExistentEmail)))
			req2.Header.Set("Content-Type", "application/json")
			req2.RemoteAddr = ip
			rec2 := httptest.NewRecorder()
			router.ServeHTTP(rec2, req2)
			require.Equal(t, http.StatusUnauthorized, rec2.Code)
			bodyFake = rec2.Body.String()
		}
		assert.Equal(t, bodyFake, bodyReal, "existing and non-existing accounts must return identical 401 responses")

		// 6th attempt -> 429 RATE_LIMIT_EXCEEDED for both
		req6 := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(fmt.Sprintf(`{"email":%q,"password":"ValidPassword123!"}`, realEmail)))
		req6.Header.Set("Content-Type", "application/json")
		req6.RemoteAddr = ip
		rec6 := httptest.NewRecorder()
		router.ServeHTTP(rec6, req6)
		require.Equal(t, http.StatusTooManyRequests, rec6.Code)
		var errResp struct {
			Success bool `json:"success"`
			Error   struct {
				Code string `json:"code"`
			} `json:"error"`
		}
		require.NoError(t, json.Unmarshal(rec6.Body.Bytes(), &errResp))
		assert.False(t, errResp.Success)
		assert.Equal(t, "RATE_LIMIT_EXCEEDED", errResp.Error.Code)
		assert.Contains(t, logBuf.String(), `"event_type":"RATE_LIMIT_EXCEEDED"`)
		assert.Contains(t, logBuf.String(), `"event_type":"SUSPICIOUS_AUTHENTICATION_ACTIVITY"`)

		// Normal user from a DIFFERENT IP is NOT locked out!
		reqOtherIP := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(fmt.Sprintf(`{"email":%q,"password":"ValidPassword123!"}`, realEmail)))
		reqOtherIP.Header.Set("Content-Type", "application/json")
		reqOtherIP.RemoteAddr = "203.0.113.99:54321"
		recOtherIP := httptest.NewRecorder()
		router.ServeHTTP(recOtherIP, reqOtherIP)
		require.Equal(t, http.StatusOK, recOtherIP.Code)
	})

	t.Run("GlobalIPLimit_Stops_PasswordSpraying_And_InvalidRequests", func(t *testing.T) {
		sprayIP := "198.51.100.77:33333"
		// 18 different emails + 2 empty/invalid requests = 20 failures from sprayIP
		for i := 0; i < 18; i++ {
			req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(fmt.Sprintf(`{"email":"spray%d@example.com","password":"wrong"}`, i)))
			req.Header.Set("Content-Type", "application/json")
			req.RemoteAddr = sprayIP
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)
			require.Equal(t, http.StatusUnauthorized, rec.Code)
		}
		for i := 0; i < 2; i++ {
			req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(`{"email":"","password":""}`))
			req.Header.Set("Content-Type", "application/json")
			req.RemoteAddr = sprayIP
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)
			require.Equal(t, http.StatusBadRequest, rec.Code)
		}

		// 21st attempt from sprayIP (even with valid email) is blocked with 429
		reqBlocked := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(fmt.Sprintf(`{"email":%q,"password":"ValidPassword123!"}`, realEmail)))
		reqBlocked.Header.Set("Content-Type", "application/json")
		reqBlocked.RemoteAddr = sprayIP
		recBlocked := httptest.NewRecorder()
		router.ServeHTTP(recBlocked, reqBlocked)
		require.Equal(t, http.StatusTooManyRequests, recBlocked.Code)
	})
}
