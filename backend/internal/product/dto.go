package product

import "time"

// CreateProductRequest creates a product and initializes its primary-store inventory to 0.
type CreateProductRequest struct {
	CategoryID    *string `json:"category_id"`
	Name          string  `json:"name"`
	SKU           *string `json:"sku"`
	Barcode       *string `json:"barcode"`
	Description   string  `json:"description,omitempty"`
	ImageURL      *string `json:"image_url"`
	PurchasePrice int64   `json:"purchase_price"`
	SellingPrice  int64   `json:"selling_price"`
	Unit          string  `json:"unit"`
	MinimumStock  string  `json:"minimum_stock,omitempty"`
}

// UpdateProductRequest updates product fields (does not modify inventory quantity).
type UpdateProductRequest struct {
	CategoryID    *string `json:"category_id"`
	Name          string  `json:"name"`
	SKU           *string `json:"sku"`
	Barcode       *string `json:"barcode"`
	Description   string  `json:"description,omitempty"`
	ImageURL      *string `json:"image_url"`
	PurchasePrice int64   `json:"purchase_price"`
	SellingPrice  int64   `json:"selling_price"`
	Unit          string  `json:"unit"`
	MinimumStock  string  `json:"minimum_stock,omitempty"`
	Status        string  `json:"status"`
}

// ListProductsQuery holds filtering, sorting, and pagination parameters.
type ListProductsQuery struct {
	Search     string
	CategoryID string
	Status     string
	SortBy     string
	Page       int
	Limit      int
}

// ProductDTO represents a product returned by the API.
type ProductDTO struct {
	ID            string    `json:"id"`
	BusinessID    string    `json:"business_id"`
	CategoryID    *string   `json:"category_id"`
	CategoryName  *string   `json:"category_name,omitempty"`
	Name          string    `json:"name"`
	SKU           *string   `json:"sku"`
	Barcode       *string   `json:"barcode"`
	Description   string    `json:"description,omitempty"`
	ImageURL      *string   `json:"image_url"`
	PurchasePrice int64     `json:"purchase_price"`
	SellingPrice  int64     `json:"selling_price"`
	Unit          string    `json:"unit"`
	MinimumStock  string    `json:"minimum_stock"`
	StockQuantity string    `json:"stock_quantity"`
	Status        string    `json:"status"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}
