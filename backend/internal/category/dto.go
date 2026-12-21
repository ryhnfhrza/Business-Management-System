package category

import "time"

// CreateCategoryRequest creates a product category.
type CreateCategoryRequest struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
}

// UpdateCategoryRequest updates a product category.
type UpdateCategoryRequest struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Status      string `json:"status"`
}

// ListCategoriesQuery holds filtering and pagination parameters.
type ListCategoriesQuery struct {
	Search string
	Status string
	Page   int
	Limit  int
}

// CategoryDTO represents a product category returned by the API.
type CategoryDTO struct {
	ID           string    `json:"id"`
	BusinessID   string    `json:"business_id"`
	Name         string    `json:"name"`
	Description  string    `json:"description,omitempty"`
	Status       string    `json:"status"`
	ProductCount int64     `json:"product_count"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}
