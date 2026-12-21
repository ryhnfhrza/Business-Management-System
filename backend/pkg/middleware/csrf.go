package middleware

import (
	"crypto/subtle"
	"net/http"

	apperrors "business-management-saas/backend/pkg/errors"
	"business-management-saas/backend/pkg/response"
)

const (
	// CSRFCookieName is the non-HttpOnly cookie read by the frontend to send X-CSRF-Token.
	CSRFCookieName = "csrf_token"
	// CSRFHeaderName is the HTTP header carrying the CSRF token on mutating requests.
	CSRFHeaderName = "X-CSRF-Token"
)

// CSRFProtect enforces Double-Submit Cookie CSRF protection on state-changing requests.
func CSRFProtect(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet, http.MethodHead, http.MethodOptions:
			next.ServeHTTP(w, r)
			return
		}

		cookie, err := r.Cookie(CSRFCookieName)
		if err != nil || cookie.Value == "" {
			response.Error(w, apperrors.New(http.StatusForbidden, "CSRF_TOKEN_INVALID", "CSRF token cookie is missing"))
			return
		}

		headerToken := r.Header.Get(CSRFHeaderName)
		if headerToken == "" {
			response.Error(w, apperrors.New(http.StatusForbidden, "CSRF_TOKEN_INVALID", "CSRF token header is missing"))
			return
		}

		if subtle.ConstantTimeCompare([]byte(cookie.Value), []byte(headerToken)) != 1 {
			response.Error(w, apperrors.New(http.StatusForbidden, "CSRF_TOKEN_INVALID", "Invalid CSRF token"))
			return
		}

		next.ServeHTTP(w, r)
	})
}
