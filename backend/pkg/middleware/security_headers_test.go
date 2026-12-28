package middleware

import (
	"crypto/tls"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSecurityHeadersWithConfig(t *testing.T) {
	okHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	t.Run("Production_StrictCSP_And_Headers", func(t *testing.T) {
		h := SecurityHeadersWithConfig(SecurityHeadersConfig{IsProduction: true})(okHandler)

		// Plain HTTP -> no HSTS
		req := httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)

		assert.Equal(t, "nosniff", rec.Header().Get("X-Content-Type-Options"))
		assert.Equal(t, "DENY", rec.Header().Get("X-Frame-Options"))
		assert.Equal(t, "strict-origin-when-cross-origin", rec.Header().Get("Referrer-Policy"))
		assert.Contains(t, rec.Header().Get("Permissions-Policy"), "microphone=()")
		csp := rec.Header().Get("Content-Security-Policy")
		assert.Contains(t, csp, "frame-ancestors 'none'")
		assert.NotContains(t, csp, "unsafe-eval")
		assert.NotContains(t, csp, "unsafe-inline")
		assert.Empty(t, rec.Header().Get("Strict-Transport-Security"))

		// Direct TLS -> HSTS set without includeSubDomains/preload
		reqTLS := httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)
		reqTLS.TLS = &tls.ConnectionState{}
		recTLS := httptest.NewRecorder()
		h.ServeHTTP(recTLS, reqTLS)
		assert.Equal(t, "max-age=31536000", recTLS.Header().Get("Strict-Transport-Security"))

		// Spoofed X-Forwarded-Proto from untrusted peer -> no HSTS
		reqSpoof := httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)
		reqSpoof.RemoteAddr = "203.0.113.50:1234"
		reqSpoof.Header.Set("X-Forwarded-Proto", "https")
		recSpoof := httptest.NewRecorder()
		h.ServeHTTP(recSpoof, reqSpoof)
		assert.Empty(t, recSpoof.Header().Get("Strict-Transport-Security"))

		// Trusted proxy X-Forwarded-Proto: https -> HSTS set
		resolver, err := NewTrustedProxyResolver([]string{"10.0.0.1"})
		require.NoError(t, err)
		prev := GetDefaultClientIPResolver()
		SetDefaultClientIPResolver(resolver)
		defer SetDefaultClientIPResolver(prev)

		reqProxy := httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)
		reqProxy.RemoteAddr = "10.0.0.1:44321"
		reqProxy.Header.Set("X-Forwarded-Proto", "https")
		recProxy := httptest.NewRecorder()
		h.ServeHTTP(recProxy, reqProxy)
		assert.Equal(t, "max-age=31536000", recProxy.Header().Get("Strict-Transport-Security"))
	})

	t.Run("Development_NoHSTS", func(t *testing.T) {
		h := SecurityHeadersWithConfig(SecurityHeadersConfig{IsProduction: false})(okHandler)
		req := httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)
		req.TLS = &tls.ConnectionState{}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		assert.Empty(t, rec.Header().Get("Strict-Transport-Security"))
		assert.Contains(t, rec.Header().Get("Content-Security-Policy"), "frame-ancestors 'none'")
	})
}
