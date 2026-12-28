package middleware

import (
	"net/http"
	"strings"
)

// SecurityHeadersConfig configures environment-aware HTTP security headers.
type SecurityHeadersConfig struct {
	IsProduction bool
}

// SecurityHeaders adds baseline HTTP security headers to every response.
func SecurityHeaders(next http.Handler) http.Handler {
	return SecurityHeadersWithConfig(SecurityHeadersConfig{})(next)
}

// SecurityHeadersWithConfig adds strict security headers including CSP, Permissions-Policy, and HTTPS-only HSTS.
func SecurityHeadersWithConfig(cfg SecurityHeadersConfig) func(http.Handler) http.Handler {
	csp := "default-src 'self'; frame-ancestors 'none'; base-uri 'self'"
	if cfg.IsProduction {
		csp = "default-src 'none'; frame-ancestors 'none'; base-uri 'none'; form-action 'self'"
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("X-Content-Type-Options", "nosniff")
			w.Header().Set("X-Frame-Options", "DENY")
			w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
			w.Header().Set("Permissions-Policy", "camera=(self), microphone=(), geolocation=(), payment=()")
			w.Header().Set("Content-Security-Policy", csp)

			if cfg.IsProduction && isHTTPSRequest(r) {
				w.Header().Set("Strict-Transport-Security", "max-age=31536000")
			}

			next.ServeHTTP(w, r)
		})
	}
}

func isHTTPSRequest(r *http.Request) bool {
	if r.TLS != nil {
		return true
	}
	if GetDefaultClientIPResolver().IsTrustedPeer(r) {
		return strings.EqualFold(strings.TrimSpace(r.Header.Get("X-Forwarded-Proto")), "https")
	}
	return false
}

// MaxBodySize limits request body size for non-multipart requests (e.g. JSON APIs).
func MaxBodySize(maxBytes int64) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ct := strings.ToLower(r.Header.Get("Content-Type"))
			if r.Body != nil && !strings.HasPrefix(ct, "multipart/form-data") {
				r.Body = http.MaxBytesReader(w, r.Body, maxBytes)
			}
			next.ServeHTTP(w, r)
		})
	}
}
