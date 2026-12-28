package authorization

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"time"

	"business-management-saas/backend/pkg/database/db"
	apperrors "business-management-saas/backend/pkg/errors"
	"business-management-saas/backend/pkg/logger"
	"business-management-saas/backend/pkg/middleware"
	"business-management-saas/backend/pkg/response"
	"business-management-saas/backend/pkg/security"
)

func extractClientIP(r *http.Request) string {
	return middleware.GetClientIP(r)
}

const (
	// SessionCookieName is the HttpOnly cookie carrying the raw session token.
	SessionCookieName = "session_id"
	// BusinessIDHeader is the HTTP header specifying the active business context.
	BusinessIDHeader = "X-Business-ID"
)

// Middleware provides authentication, password-change enforcement, tenant isolation, and RBAC.
type Middleware struct {
	sqlDB   *sql.DB
	queries *db.Queries
}

// NewMiddleware creates a new authorization Middleware.
func NewMiddleware(sqlDB *sql.DB) *Middleware {
	return &Middleware{sqlDB: sqlDB, queries: db.New(sqlDB)}
}

// ApplyPermissionOverrides merges per-membership custom permission overrides into the role permission map.
func ApplyPermissionOverrides(ctx context.Context, sqlDB *sql.DB, membershipID string, perms map[string]bool) error {
	rows, err := sqlDB.QueryContext(ctx, `SELECT permission_code, allowed FROM membership_permission_overrides WHERE membership_id = ?`, membershipID)
	if err != nil {
		return err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var code string
		var allowed bool
		if err := rows.Scan(&code, &allowed); err != nil {
			return err
		}
		if allowed {
			perms[code] = true
		} else {
			delete(perms, code)
		}
	}
	return rows.Err()
}

// Authenticate validates the HttpOnly session cookie against the sessions table.
func (m *Middleware) Authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie(SessionCookieName)
		if err != nil || cookie.Value == "" {
			response.Error(w, apperrors.New(http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required"))
			return
		}

		tokenHash := security.HashToken(cookie.Value)
		sess, err := m.queries.GetSessionByTokenHash(r.Context(), tokenHash)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				response.Error(w, apperrors.New(http.StatusUnauthorized, "UNAUTHORIZED", "Invalid or expired session"))
				return
			}
			response.Error(w, apperrors.InternalError(err))
			return
		}

		if sess.RevokedAt.Valid || time.Now().UTC().After(sess.ExpiresAt) {
			reason := "SESSION_EXPIRED"
			if sess.RevokedAt.Valid {
				reason = "SESSION_REVOKED"
			}
			logger.LogSecurityEvent(r.Context(), nil, logger.SecurityEvent{
				EventType:   logger.EventSessionExpired,
				ActorUserID: sess.UserID,
				SourceIP:    extractClientIP(r),
				RequestID:   middleware.GetRequestID(r.Context()),
				Endpoint:    r.Method + " " + r.URL.Path,
				Outcome:     "DENIED",
				Reason:      reason,
			})
			response.Error(w, apperrors.New(http.StatusUnauthorized, "UNAUTHORIZED", "Invalid or expired session"))
			return
		}

		user, err := m.queries.GetUserByID(r.Context(), sess.UserID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				response.Error(w, apperrors.New(http.StatusUnauthorized, "UNAUTHORIZED", "Invalid session user"))
				return
			}
			response.Error(w, apperrors.InternalError(err))
			return
		}

		if user.Status != "ACTIVE" {
			response.Error(w, apperrors.New(http.StatusUnauthorized, "UNAUTHORIZED", "User account is inactive"))
			return
		}

		ctx := WithAuthContext(r.Context(), AuthContext{
			UserID:             user.ID,
			SessionID:          sess.ID,
			MustChangePassword: user.MustChangePassword,
		})
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// RequirePasswordChanged blocks operational endpoints until must_change_password is false.
func (m *Middleware) RequirePasswordChanged(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ac, ok := GetAuthContext(r.Context())
		if !ok {
			response.Error(w, apperrors.New(http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required"))
			return
		}
		if ac.MustChangePassword {
			response.Error(w, apperrors.New(http.StatusForbidden, "PASSWORD_CHANGE_REQUIRED", "Password change required before accessing business features"))
			return
		}
		next.ServeHTTP(w, r)
	})
}

// RequireTenant validates X-Business-ID against active memberships and loads user permissions.
func (m *Middleware) RequireTenant(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ac, ok := GetAuthContext(r.Context())
		if !ok {
			response.Error(w, apperrors.New(http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required"))
			return
		}

		businessID := r.Header.Get(BusinessIDHeader)
		if businessID == "" {
			response.Error(w, apperrors.ValidationError("X-Business-ID header is required"))
			return
		}

		membership, err := m.queries.GetActiveMembership(r.Context(), db.GetActiveMembershipParams{
			BusinessID: businessID,
			UserID:     ac.UserID,
		})
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				logger.LogSecurityEvent(r.Context(), nil, logger.SecurityEvent{
					EventType:   logger.EventCrossTenantAccessAttempt,
					ActorUserID: ac.UserID,
					BusinessID:  businessID,
					SourceIP:    extractClientIP(r),
					RequestID:   middleware.GetRequestID(r.Context()),
					Endpoint:    r.Method + " " + r.URL.Path,
					Outcome:     "DENIED",
					Reason:      "BUSINESS_ACCESS_DENIED",
				})
				response.Error(w, apperrors.New(http.StatusForbidden, "BUSINESS_ACCESS_DENIED", "You do not have active access to this business"))
				return
			}
			response.Error(w, apperrors.InternalError(err))
			return
		}

		permCodes, err := m.queries.ListPermissionsByMembershipID(r.Context(), membership.ID)
		if err != nil {
			response.Error(w, apperrors.InternalError(err))
			return
		}

		perms := make(map[string]bool, len(permCodes))
		for _, code := range permCodes {
			perms[code] = true
		}
		if err := ApplyPermissionOverrides(r.Context(), m.sqlDB, membership.ID, perms); err != nil {
			response.Error(w, apperrors.InternalError(err))
			return
		}

		ctx := WithTenantContext(r.Context(), TenantContext{
			BusinessID:   businessID,
			MembershipID: membership.ID,
			RoleName:     membership.RoleName,
			Permissions:  perms,
		})
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// RequirePermission enforces that the authenticated tenant member holds the specified permission code.
func (m *Middleware) RequirePermission(permissionCode string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			tc, ok := GetTenantContext(r.Context())
			if !ok {
				response.Error(w, apperrors.New(http.StatusForbidden, "BUSINESS_ACCESS_DENIED", "Business context is required"))
				return
			}

			if !tc.HasPermission(permissionCode) {
				ac, _ := GetAuthContext(r.Context())
				logger.LogSecurityEvent(r.Context(), nil, logger.SecurityEvent{
					EventType:   logger.EventAccessDenied,
					ActorUserID: ac.UserID,
					BusinessID:  tc.BusinessID,
					SourceIP:    extractClientIP(r),
					RequestID:   middleware.GetRequestID(r.Context()),
					Endpoint:    r.Method + " " + r.URL.Path,
					Outcome:     "DENIED",
					Reason:      "PERMISSION_DENIED:" + permissionCode,
				})
				logger.LogSecurityEvent(r.Context(), nil, logger.SecurityEvent{
					EventType:   logger.EventInvalidRoleAccess,
					ActorUserID: ac.UserID,
					BusinessID:  tc.BusinessID,
					SourceIP:    extractClientIP(r),
					RequestID:   middleware.GetRequestID(r.Context()),
					Endpoint:    r.Method + " " + r.URL.Path,
					Outcome:     "DENIED",
					Reason:      "ROLE_" + tc.RoleName + "_MISSING_" + permissionCode,
				})
				response.Error(w, apperrors.New(http.StatusForbidden, "FORBIDDEN", "You do not have permission to perform this action"))
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
