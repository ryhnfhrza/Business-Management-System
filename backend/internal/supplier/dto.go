package supplier

import "time"

// SupplierDTO represents a business supplier.
type SupplierDTO struct {
	ID            string    `json:"id"`
	BusinessID    string    `json:"business_id"`
	SupplierCode  string    `json:"supplier_code"`
	Name          string    `json:"name"`
	ContactPerson *string   `json:"contact_person"`
	Phone         *string   `json:"phone"`
	Email         *string   `json:"email"`
	Address       *string   `json:"address"`
	Notes         *string   `json:"notes"`
	IsActive      bool      `json:"is_active"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// CreateSupplierRequest represents input for creating a supplier.
type CreateSupplierRequest struct {
	Name          string  `json:"name"`
	ContactPerson *string `json:"contact_person"`
	Phone         *string `json:"phone"`
	Email         *string `json:"email"`
	Address       *string `json:"address"`
	Notes         *string `json:"notes"`
}

// UpdateSupplierRequest represents input for updating a supplier.
type UpdateSupplierRequest struct {
	Name          string  `json:"name"`
	ContactPerson *string `json:"contact_person"`
	Phone         *string `json:"phone"`
	Email         *string `json:"email"`
	Address       *string `json:"address"`
	Notes         *string `json:"notes"`
}

// UpdateStatusRequest represents input for activating or deactivating a supplier.
type UpdateStatusRequest struct {
	IsActive bool `json:"is_active"`
}

// ListQuery contains filtering, sorting, and pagination parameters.
type ListQuery struct {
	Search    string
	IsActive  *bool
	StartDate string
	EndDate   string
	SortBy    string
	Page      int
	Limit     int
}
