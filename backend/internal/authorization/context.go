package authorization

import "context"

type ctxKey string

const (
	authContextKey   ctxKey = "auth_context"
	tenantContextKey ctxKey = "tenant_context"
)

// AuthContext holds the authenticated user and session metadata.
type AuthContext struct {
	UserID             string
	SessionID          string
	MustChangePassword bool
}

// TenantContext holds the verified business membership and permissions for the active request.
type TenantContext struct {
	BusinessID   string
	MembershipID string
	RoleName     string
	Permissions  map[string]bool
}

// WithAuthContext stores AuthContext in ctx.
func WithAuthContext(ctx context.Context, ac AuthContext) context.Context {
	return context.WithValue(ctx, authContextKey, ac)
}

// GetAuthContext retrieves AuthContext from ctx.
func GetAuthContext(ctx context.Context) (AuthContext, bool) {
	ac, ok := ctx.Value(authContextKey).(AuthContext)
	return ac, ok
}

// WithTenantContext stores TenantContext in ctx.
func WithTenantContext(ctx context.Context, tc TenantContext) context.Context {
	return context.WithValue(ctx, tenantContextKey, tc)
}

// GetTenantContext retrieves TenantContext from ctx.
func GetTenantContext(ctx context.Context) (TenantContext, bool) {
	tc, ok := ctx.Value(tenantContextKey).(TenantContext)
	return tc, ok
}

// HasPermission checks if the tenant context includes the given permission code.
func (tc TenantContext) HasPermission(code string) bool {
	return tc.Permissions[code]
}
