package membership

// CreateCashierRequest is used by an Owner to onboard a new staff member (Cashier, Warehouse, Finance, Store Manager).
type CreateCashierRequest struct {
	Name              string `json:"name"`
	Email             string `json:"email"`
	TemporaryPassword string `json:"temporary_password"`
	Role              string `json:"role,omitempty"`
	StoreID           string `json:"store_id,omitempty"`
}

// UpdateMemberStatusRequest updates a member's ACTIVE / INACTIVE status.
type UpdateMemberStatusRequest struct {
	Status string `json:"status"`
}

// MemberDTO represents a business member and their role.
type MemberDTO struct {
	MembershipID       string `json:"membership_id"`
	BusinessID         string `json:"business_id"`
	UserID             string `json:"user_id"`
	Name               string `json:"name"`
	Email              string `json:"email"`
	Role               string `json:"role"`
	Status             string `json:"status"`
	MustChangePassword bool   `json:"must_change_password"`
}

// PermissionItemDTO describes an available RBAC permission.
type PermissionItemDTO struct {
	Code        string `json:"code"`
	Description string `json:"description"`
}

// MemberPermissionsDTO returns role permissions, effective permissions, and all available permissions.
type MemberPermissionsDTO struct {
	MembershipID         string              `json:"membership_id"`
	Role                 string              `json:"role"`
	RolePermissions      []string            `json:"role_permissions"`
	EffectivePermissions []string            `json:"effective_permissions"`
	AllPermissions       []PermissionItemDTO `json:"all_permissions"`
}
