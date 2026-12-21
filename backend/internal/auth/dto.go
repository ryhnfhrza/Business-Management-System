package auth

// RegisterRequest is the 1-step atomic Owner + Business registration payload.
type RegisterRequest struct {
	Name                 string `json:"name"`
	Email                string `json:"email"`
	Password             string `json:"password"`
	PasswordConfirmation string `json:"password_confirmation"`
	BusinessName         string `json:"business_name"`
	BusinessCategory     string `json:"business_category"`
	BusinessDescription  string `json:"business_description,omitempty"`
	Phone                string `json:"phone,omitempty"`
	Address              string `json:"address,omitempty"`
	TaxPercentage        string `json:"tax_percentage,omitempty"`
}

// LoginRequest is the email/password login payload.
type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// UpdateProfileRequest updates the current user's name and avatar URL.
type UpdateProfileRequest struct {
	Name      string  `json:"name"`
	AvatarURL *string `json:"avatar_url"`
}

// ChangePasswordRequest updates the current user's password.
type ChangePasswordRequest struct {
	OldPassword             string `json:"old_password"`
	NewPassword             string `json:"new_password"`
	NewPasswordConfirmation string `json:"new_password_confirmation"`
}

// UserDTO is the safe public representation of a user (never exposes password_hash).
type UserDTO struct {
	ID                 string  `json:"id"`
	Name               string  `json:"name"`
	Email              string  `json:"email"`
	AvatarURL          *string `json:"avatar_url"`
	Status             string  `json:"status"`
	MustChangePassword bool    `json:"must_change_password"`
}

// BusinessSummaryDTO represents a business membership entry returned on /auth/me.
type BusinessSummaryDTO struct {
	ID                  string `json:"id"`
	TenantID            string `json:"tenant_id"`
	Name                string `json:"name"`
	Category            string `json:"category,omitempty"`
	BusinessModel       string `json:"business_model"`
	EnableConsignment   bool   `json:"enable_consignment"`
	EnableBatchExpiry   bool   `json:"enable_batch_expiry"`
	AutoOpenCashDrawer  bool   `json:"auto_open_cash_drawer"`
	Currency            string `json:"currency"`
	Timezone            string `json:"timezone"`
	TaxPercentage       string `json:"tax_percentage"`
	Role                string `json:"role"`
	PrimaryStoreID      string `json:"primary_store_id"`
	PrimaryStoreName    string `json:"primary_store_name"`
}

// MeResponse represents the authenticated user's profile, businesses, and active permissions.
type MeResponse struct {
	User              UserDTO              `json:"user"`
	Businesses        []BusinessSummaryDTO `json:"businesses"`
	ActiveBusinessID  string               `json:"active_business_id,omitempty"`
	ActiveRole        string               `json:"active_role,omitempty"`
	ActivePermissions []string             `json:"active_permissions,omitempty"`
}

// AuthResponse is returned by register and login.
type AuthResponse struct {
	User             UserDTO `json:"user"`
	ActiveBusinessID string  `json:"active_business_id,omitempty"`
	CSRFToken        string  `json:"csrf_token"`
}
