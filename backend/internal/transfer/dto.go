package transfer

import "time"

// TransferItemInput represents a product & quantity in a stock transfer.
type TransferItemInput struct {
	ProductID string `json:"product_id"`
	Quantity  string `json:"quantity"`
}

// CreateTransferRequest represents payload for POST /stock-transfers.
type CreateTransferRequest struct {
	FromStoreID  string              `json:"from_store_id"`
	ToStoreID    string              `json:"to_store_id"`
	TransferDate string              `json:"transfer_date"`
	Notes        *string             `json:"notes"`
	Items        []TransferItemInput `json:"items"`
}

// CancelTransferRequest represents payload for POST /stock-transfers/{id}/cancel.
type CancelTransferRequest struct {
	Reason string `json:"reason"`
}

// TransferItemDTO represents a line item in a stock transfer.
type TransferItemDTO struct {
	ID          string  `json:"id"`
	TransferID  string  `json:"transfer_id"`
	ProductID   string  `json:"product_id"`
	ProductName string  `json:"product_name"`
	SKU         *string `json:"sku"`
	Unit        string  `json:"unit"`
	Quantity    string  `json:"quantity"`
}

// TransferListItemDTO represents a row in the stock transfers list.
type TransferListItemDTO struct {
	ID             string    `json:"id"`
	BusinessID     string    `json:"business_id"`
	FromStoreID    string    `json:"from_store_id"`
	FromStoreName  string    `json:"from_store_name"`
	ToStoreID      string    `json:"to_store_id"`
	ToStoreName    string    `json:"to_store_name"`
	TransferNumber string    `json:"transfer_number"`
	TransferDate   time.Time `json:"transfer_date"`
	Status         string    `json:"status"`
	Notes          *string   `json:"notes"`
	ItemCount      int64     `json:"item_count"`
	CreatedByName  string    `json:"created_by_name"`
	CreatedAt      time.Time `json:"created_at"`
}

// TransferDetailDTO represents full details of a stock transfer.
type TransferDetailDTO struct {
	ID             string            `json:"id"`
	BusinessID     string            `json:"business_id"`
	FromStoreID    string            `json:"from_store_id"`
	FromStoreName  string            `json:"from_store_name"`
	ToStoreID      string            `json:"to_store_id"`
	ToStoreName    string            `json:"to_store_name"`
	TransferNumber string            `json:"transfer_number"`
	TransferDate   time.Time         `json:"transfer_date"`
	Status         string            `json:"status"`
	Notes          *string           `json:"notes"`
	CreatedByName  string            `json:"created_by_name"`
	DispatchedAt   *time.Time        `json:"dispatched_at,omitempty"`
	ReceivedAt     *time.Time        `json:"received_at,omitempty"`
	CancelledAt    *time.Time        `json:"cancelled_at,omitempty"`
	CancelReason   *string           `json:"cancel_reason,omitempty"`
	Items          []TransferItemDTO `json:"items"`
	CreatedAt      time.Time         `json:"created_at"`
	UpdatedAt      time.Time         `json:"updated_at"`
}

// ListQuery holds filtering and pagination parameters.
type ListQuery struct {
	StoreID string
	Status  string
	Search  string
	Page    int
	Limit   int
}
