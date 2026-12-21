package inventory

import "time"

// StockInRequest adds stock to the target store inventory.
type StockInRequest struct {
	StoreID   string `json:"store_id,omitempty"`
	ProductID string `json:"product_id"`
	Quantity  string `json:"quantity"`
	Notes     string `json:"notes,omitempty"`
}

// StockOutRequest deducts stock from the target store inventory with a mandatory reason.
type StockOutRequest struct {
	StoreID   string `json:"store_id,omitempty"`
	ProductID string `json:"product_id"`
	Quantity  string `json:"quantity"`
	Notes     string `json:"notes"`
}

// StockAdjustmentRequest adjusts system stock to match actual physical count.
type StockAdjustmentRequest struct {
	StoreID        string `json:"store_id,omitempty"`
	ProductID      string `json:"product_id"`
	ActualQuantity string `json:"actual_quantity"`
	Notes          string `json:"notes"`
}

// ListInventoryQuery holds filtering and pagination parameters for inventory lists.
type ListInventoryQuery struct {
	StoreID      string
	Search       string
	LowStockOnly bool
	Page         int
	Limit        int
}

// ListMovementsQuery holds filtering, sorting, and pagination parameters for stock movements.
type ListMovementsQuery struct {
	StoreID      string
	ProductID    string
	MovementType string
	StartDate    string
	EndDate      string
	Search       string
	SortDir      string
	Page         int
	Limit        int
}

// InventorySummaryDTO provides overview counts for active products in the primary store.
type InventorySummaryDTO struct {
	TotalProducts   int64 `json:"total_products"`
	InStockCount    int64 `json:"in_stock_count"`
	LowStockCount   int64 `json:"low_stock_count"`
	OutOfStockCount int64 `json:"out_of_stock_count"`
}

// InventoryItemDTO represents a product's current inventory state.
type InventoryItemDTO struct {
	ID            string    `json:"id"`
	BusinessID    string    `json:"business_id"`
	StoreID       string    `json:"store_id"`
	ProductID     string    `json:"product_id"`
	ProductName   string    `json:"product_name"`
	SKU           *string   `json:"sku"`
	Barcode       *string   `json:"barcode"`
	Unit          string    `json:"unit"`
	MinimumStock  string    `json:"minimum_stock"`
	Quantity      string    `json:"quantity"`
	IsLowStock    bool      `json:"is_low_stock"`
	IsOutOfStock  bool      `json:"is_out_of_stock"`
	ProductStatus string    `json:"product_status"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// StockMovementDTO represents a single immutable stock movement history entry.
type StockMovementDTO struct {
	ID             string    `json:"id"`
	BusinessID     string    `json:"business_id"`
	StoreID        string    `json:"store_id"`
	ProductID      string    `json:"product_id"`
	ProductName    string    `json:"product_name"`
	SKU            *string   `json:"sku"`
	Unit           string    `json:"unit"`
	MovementType   string    `json:"movement_type"`
	Quantity       string    `json:"quantity"`
	QuantityBefore string    `json:"quantity_before"`
	QuantityAfter  string    `json:"quantity_after"`
	Difference     string    `json:"difference"`
	Notes          string    `json:"notes,omitempty"`
	CreatedBy      string    `json:"created_by"`
	CreatedByName  string    `json:"created_by_name"`
	CreatedAt      time.Time `json:"created_at"`
}
