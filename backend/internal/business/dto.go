package business

// CreateBusinessRequest creates an additional business for an authenticated user.
type CreateBusinessRequest struct {
	Name          string `json:"name"`
	Category      string `json:"category"`
	Description   string `json:"description,omitempty"`
	Phone         string `json:"phone,omitempty"`
	Email         string `json:"email,omitempty"`
	Address       string `json:"address,omitempty"`
	TaxPercentage string `json:"tax_percentage,omitempty"`
}

// UpdateBusinessRequest updates the active business profile and tax settings.
type UpdateBusinessRequest struct {
	Name               string `json:"name"`
	Category           string `json:"category"`
	BusinessModel      string `json:"business_model,omitempty"`
	EnableConsignment  *bool  `json:"enable_consignment,omitempty"`
	EnableBatchExpiry  *bool  `json:"enable_batch_expiry,omitempty"`
	AutoOpenCashDrawer *bool  `json:"auto_open_cash_drawer,omitempty"`
	Description        string `json:"description,omitempty"`
	Phone              string `json:"phone,omitempty"`
	Email              string `json:"email,omitempty"`
	Address            string `json:"address,omitempty"`
	TaxPercentage      string `json:"tax_percentage"`
}

// UpdateStoreRequest updates the primary store info.
type UpdateStoreRequest struct {
	Name    string `json:"name"`
	Address string `json:"address,omitempty"`
	Phone   string `json:"phone,omitempty"`
}

// BusinessDTO represents a business profile.
type BusinessDTO struct {
	ID                 string  `json:"id"`
	TenantID           string  `json:"tenant_id"`
	Name               string  `json:"name"`
	Category           string  `json:"category,omitempty"`
	BusinessModel      string  `json:"business_model"`
	EnableConsignment  bool    `json:"enable_consignment"`
	EnableBatchExpiry  bool    `json:"enable_batch_expiry"`
	AutoOpenCashDrawer bool    `json:"auto_open_cash_drawer"`
	Description        string  `json:"description,omitempty"`
	Phone              string  `json:"phone,omitempty"`
	Email              string  `json:"email,omitempty"`
	Address            string  `json:"address,omitempty"`
	LogoURL            *string `json:"logo_url,omitempty"`
	Currency           string  `json:"currency"`
	Timezone           string  `json:"timezone"`
	TaxPercentage      string  `json:"tax_percentage"`
	Status             string  `json:"status"`
}

// StoreDTO represents a store/branch profile.
type StoreDTO struct {
	ID         string `json:"id"`
	BusinessID string `json:"business_id"`
	Name       string `json:"name"`
	Code       string `json:"code"`
	Address    string `json:"address,omitempty"`
	Phone      string `json:"phone,omitempty"`
	Timezone   string `json:"timezone"`
	IsPrimary  bool   `json:"is_primary"`
	Status     string `json:"status"`
}

// CreateStoreRequest represents payload for creating a new store/branch.
type CreateStoreRequest struct {
	Name     string `json:"name"`
	Code     string `json:"code"`
	Address  string `json:"address"`
	Phone    string `json:"phone"`
	Timezone string `json:"timezone"`
}

// UpdateStoreStatusRequest represents payload for activating or deactivating a store.
type UpdateStoreStatusRequest struct {
	Status string `json:"status"`
}
