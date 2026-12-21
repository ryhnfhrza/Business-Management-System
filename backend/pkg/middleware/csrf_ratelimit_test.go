package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCSRFProtect(t *testing.T) {
	handler := CSRFProtect(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	t.Run("GET passes without CSRF", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		assert.Equal(t, http.StatusOK, rec.Code)
	})

	t.Run("POST without cookie rejected", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/test", nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		assert.Equal(t, http.StatusForbidden, rec.Code)
	})

	t.Run("POST with mismatched token rejected", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/test", nil)
		req.AddCookie(&http.Cookie{Name: CSRFCookieName, Value: "token-a"})
		req.Header.Set(CSRFHeaderName, "token-b")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		assert.Equal(t, http.StatusForbidden, rec.Code)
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
