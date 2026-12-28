package middleware

import (
	"bytes"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"business-management-saas/backend/pkg/logger"
)

func TestCSRFProtect(t *testing.T) {
	var buf bytes.Buffer
	prev := logger.GetDefaultSecurityLogger()
	logger.SetDefaultSecurityLogger(slog.New(slog.NewJSONHandler(&buf, nil)))
	logger.ResetSecurityEventFloodControl()
	defer logger.SetDefaultSecurityLogger(prev)

	handler := CSRFProtect(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	t.Run("GET passes without CSRF", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		assert.Equal(t, http.StatusOK, rec.Code)
	})

	t.Run("POST without cookie rejected and logged", func(t *testing.T) {
		buf.Reset()
		req := httptest.NewRequest(http.MethodPost, "/test", nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		assert.Equal(t, http.StatusForbidden, rec.Code)
		assert.Contains(t, buf.String(), `"event_type":"CSRF_REJECTED"`)
		assert.Contains(t, buf.String(), `"reason":"CSRF_COOKIE_MISSING"`)
	})

	t.Run("POST with mismatched token rejected without leaking token", func(t *testing.T) {
		buf.Reset()
		req := httptest.NewRequest(http.MethodPost, "/test", nil)
		req.AddCookie(&http.Cookie{Name: CSRFCookieName, Value: "secret-cookie-val"})
		req.Header.Set(CSRFHeaderName, "secret-header-val")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		assert.Equal(t, http.StatusForbidden, rec.Code)
		assert.Contains(t, buf.String(), `"event_type":"CSRF_REJECTED"`)
		assert.NotContains(t, buf.String(), "secret-cookie-val")
		assert.NotContains(t, buf.String(), "secret-header-val")
	})

	t.Run("POST with matching token passes", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/test", nil)
		req.AddCookie(&http.Cookie{Name: CSRFCookieName, Value: "token-valid"})
		req.Header.Set(CSRFHeaderName, "token-valid")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		assert.Equal(t, http.StatusOK, rec.Code)
	})
}

func TestAuthRateLimiter(t *testing.T) {
	rl := NewAuthRateLimiter(3, 15*time.Minute)
	key := "127.0.0.1:user@example.com"

	require.NoError(t, rl.Check(key))
	rl.RecordFailure(key)
	rl.RecordFailure(key)
	require.NoError(t, rl.Check(key))
	rl.RecordFailure(key)
	require.Error(t, rl.Check(key))

	rl.Reset(key)
	require.NoError(t, rl.Check(key))
}

func TestAuthRateLimiter_LayeredIPAndCooldown(t *testing.T) {
	rl := NewAuthRateLimiterWithConfig(RateLimitConfig{
		MaxAttempts:   3,
		Window:        50 * time.Millisecond,
		IPMaxAttempts: 5,
		IPWindow:      80 * time.Millisecond,
		BaseCooldown:  60 * time.Millisecond,
		MaxCooldown:   240 * time.Millisecond,
	})

	// 1. Per-account limit triggers cooldown after 3 failures
	for i := 0; i < 3; i++ {
		_, err := rl.CheckLogin("10.0.0.1", "a@example.com")
		require.NoError(t, err)
		rl.RecordLoginFailure("10.0.0.1", "a@example.com")
	}
	scope, err := rl.CheckLogin("10.0.0.1", "a@example.com")
	require.Error(t, err)
	assert.Equal(t, "ip_email", scope)

	// Another email from same IP still allowed until IPMaxAttempts (5) is reached
	_, err = rl.CheckLogin("10.0.0.1", "b@example.com")
	require.NoError(t, err)
	rl.RecordLoginFailure("10.0.0.1", "b@example.com")
	rl.RecordLoginFailure("10.0.0.1", "c@example.com")

	// Now 5 total failures from 10.0.0.1 -> IP limit blocks even a brand-new email
	scope, err = rl.CheckLogin("10.0.0.1", "fresh@example.com")
	require.Error(t, err)
	assert.Equal(t, "ip", scope)

	// Wait for cooldown & IP window to expire -> normal login allowed again (no permanent lockout)
	time.Sleep(90 * time.Millisecond)
	_, err = rl.CheckLogin("10.0.0.1", "a@example.com")
	require.NoError(t, err)
	_, err = rl.CheckLogin("10.0.0.1", "fresh@example.com")
	require.NoError(t, err)
}

func TestAuthRateLimiter_Concurrency(t *testing.T) {
	rl := NewAuthRateLimiter(5, time.Minute)
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			_, _ = rl.CheckLogin("10.0.0.9", "race@example.com")
			rl.RecordLoginFailure("10.0.0.9", "race@example.com")
			if idx%5 == 0 {
				rl.ResetLogin("10.0.0.9", "race@example.com")
			}
		}(i)
	}
	wg.Wait()
}
