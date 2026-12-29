package auth

import (
	"encoding/json"
	"net/http"
	"time"

	"business-management-saas/backend/internal/authorization"
	apperrors "business-management-saas/backend/pkg/errors"
	"business-management-saas/backend/pkg/logger"
	"business-management-saas/backend/pkg/middleware"
	"business-management-saas/backend/pkg/response"
)

// Handler handles HTTP requests for authentication and profile.
type Handler struct {
	service      Service
	isProduction bool
}

// NewHandler creates a new auth Handler.
func NewHandler(service Service, appEnv string) *Handler {
	return &Handler{
		service:      service,
		isProduction: appEnv == "production",
	}
}

// Register handles POST /api/v1/auth/register.
func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	var req RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, apperrors.ValidationError("Invalid JSON request body"))
		return
	}

	res, tokens, err := h.service.Register(r.Context(), req, extractIP(r))
	if err != nil {
		response.Error(w, err)
		return
	}

	h.setAuthCookies(w, tokens)
	response.Success(w, http.StatusCreated, "Registration successful", res)
}

// Login handles POST /api/v1/auth/login.
func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, apperrors.ValidationError("Invalid JSON request body"))
		return
	}

	res, tokens, err := h.service.Login(r.Context(), req, extractIP(r))
	if err != nil {
		response.Error(w, err)
		return
	}

	h.setAuthCookies(w, tokens)
	response.Success(w, http.StatusOK, "Login successful", res)
}

// Logout handles POST /api/v1/auth/logout.
func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	ac, ok := authorization.GetAuthContext(r.Context())
	if ok {
		if err := h.service.Logout(r.Context(), ac.SessionID); err != nil {
			response.Error(w, err)
			return
		}
		logger.LogSecurityEvent(r.Context(), nil, logger.SecurityEvent{
			EventType:   logger.EventLogout,
			ActorUserID: ac.UserID,
			SourceIP:    extractIP(r),
			RequestID:   middleware.GetRequestID(r.Context()),
			Endpoint:    "POST /api/v1/auth/logout",
			Outcome:     "SUCCESS",
		})
	}

	h.clearAuthCookies(w)
	response.Success(w, http.StatusOK, "Logout successful", nil)
}

// Me handles GET /api/v1/auth/me.
func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	ac, ok := authorization.GetAuthContext(r.Context())
	if !ok {
		response.Error(w, apperrors.New(http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required"))
		return
	}

	requestedBizID := r.Header.Get(authorization.BusinessIDHeader)
	res, err := h.service.Me(r.Context(), ac.UserID, requestedBizID)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.Success(w, http.StatusOK, "Authenticated user retrieved", res)
}

// UpdateProfile handles PATCH /api/v1/auth/profile.
func (h *Handler) UpdateProfile(w http.ResponseWriter, r *http.Request) {
	ac, ok := authorization.GetAuthContext(r.Context())
	if !ok {
		response.Error(w, apperrors.New(http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required"))
		return
	}

	var req UpdateProfileRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, apperrors.ValidationError("Invalid JSON request body"))
		return
	}

	userDTO, err := h.service.UpdateProfile(r.Context(), ac.UserID, req)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.Success(w, http.StatusOK, "Profile updated successfully", userDTO)
}

// ChangePassword handles POST /api/v1/auth/change-password.
func (h *Handler) ChangePassword(w http.ResponseWriter, r *http.Request) {
	ac, ok := authorization.GetAuthContext(r.Context())
	if !ok {
		response.Error(w, apperrors.New(http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required"))
		return
	}

	var req ChangePasswordRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, apperrors.ValidationError("Invalid JSON request body"))
		return
	}

	if err := h.service.ChangePassword(r.Context(), ac.UserID, ac.SessionID, req, extractIP(r)); err != nil {
		response.Error(w, err)
		return
	}

	response.Success(w, http.StatusOK, "Password changed successfully", nil)
}

func (h *Handler) setAuthCookies(w http.ResponseWriter, tokens SessionTokens) {
	http.SetCookie(w, &http.Cookie{ // nosemgrep: go.lang.security.audit.net.cookie-missing-secure.cookie-missing-secure -- Secure is dynamically enabled when APP_ENV=production
		Name:     authorization.SessionCookieName,
		Value:    tokens.RawSessionToken,
		Path:     "/",
		Expires:  tokens.ExpiresAt,
		HttpOnly: true,
		Secure:   h.isProduction,
		SameSite: http.SameSiteLaxMode,
	})

	http.SetCookie(w, &http.Cookie{ // nosemgrep: go.lang.security.audit.net.cookie-missing-httponly.cookie-missing-httponly, go.lang.security.audit.net.cookie-missing-secure.cookie-missing-secure -- Double-Submit CSRF cookie requires JS read; Secure enabled in production
		Name:     middleware.CSRFCookieName,
		Value:    tokens.CSRFToken,
		Path:     "/",
		Expires:  tokens.ExpiresAt,
		HttpOnly: false, // Readable by frontend to send via X-CSRF-Token
		Secure:   h.isProduction,
		SameSite: http.SameSiteLaxMode,
	})
}

func (h *Handler) clearAuthCookies(w http.ResponseWriter) {
	expired := time.Unix(0, 0).UTC()
	http.SetCookie(w, &http.Cookie{ // nosemgrep: go.lang.security.audit.net.cookie-missing-secure.cookie-missing-secure -- Secure is dynamically enabled when APP_ENV=production
		Name:     authorization.SessionCookieName,
		Value:    "",
		Path:     "/",
		Expires:  expired,
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   h.isProduction,
		SameSite: http.SameSiteLaxMode,
	})
	http.SetCookie(w, &http.Cookie{ // nosemgrep: go.lang.security.audit.net.cookie-missing-httponly.cookie-missing-httponly, go.lang.security.audit.net.cookie-missing-secure.cookie-missing-secure -- Double-Submit CSRF cookie requires JS read; Secure enabled in production
		Name:     middleware.CSRFCookieName,
		Value:    "",
		Path:     "/",
		Expires:  expired,
		MaxAge:   -1,
		HttpOnly: false,
		Secure:   h.isProduction,
		SameSite: http.SameSiteLaxMode,
	})
}

func extractIP(r *http.Request) string {
	return middleware.GetClientIP(r)
}
