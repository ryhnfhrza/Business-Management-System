package purchase

import "time"

// PurchaseItemInput represents an item when creating or updating a purchase.
type PurchaseItemInput struct {
	ProductID string `json:"product_id"`
	Quantity  string `json:"quantity"`
	UnitCost  int64  `json:"unit_cost"`
}

// CreatePurchaseRequest represents payload for POST /purchases.
type CreatePurchaseRequest struct {
	StoreID      string              `json:"store_id,omitempty"`
	SupplierID   string              `json:"supplier_id"`
	PurchaseDate string              `json:"purchase_date"`
	Notes        *string             `json:"notes"`
	Items        []PurchaseItemInput `json:"items"`
}

// UpdatePurchaseRequest represents payload for PUT /purchases/{id}.
type UpdatePurchaseRequest struct {
	SupplierID   string              `json:"supplier_id"`
	PurchaseDate string              `json:"purchase_date"`
	Notes        *string             `json:"notes"`
	Items        []PurchaseItemInput `json:"items"`
}

// CancelPurchaseRequest represents payload for POST /purchases/{id}/cancel.
type CancelPurchaseRequest struct {
	Reason string `json:"reason"`
}

// ReceiveItemInput represents a received item quantity in Goods Receipt.
type ReceiveItemInput struct {
	PurchaseItemID   string `json:"purchase_item_id"`
	QuantityReceived string `json:"quantity_received"`
}

// ReceivePurchaseRequest represents payload for POST /purchases/{id}/receive.
type ReceivePurchaseRequest struct {
	Notes *string            `json:"notes"`
	Items []ReceiveItemInput `json:"items"`
}

// RecordPaymentRequest represents payload for POST /purchases/{id}/payments.
type RecordPaymentRequest struct {
	PaymentDate     string  `json:"payment_date"`
	Amount          int64   `json:"amount"`
	PaymentMethod   string  `json:"payment_method"`
	ReferenceNumber *string `json:"reference_number"`
	Notes           *string `json:"notes"`
}

// PurchaseItemDTO represents a purchase line item snapshot.
type PurchaseItemDTO struct {
	ID                string  `json:"id"`
	PurchaseID        string  `json:"purchase_id"`
	ProductID         string  `json:"product_id"`
	ProductName       string  `json:"product_name"`
	SKU               *string `json:"sku"`
	Unit              string  `json:"unit"`
	Quantity          string  `json:"quantity"`
	ReceivedQuantity  string  `json:"received_quantity"`
	RemainingQuantity string  `json:"remaining_quantity"`
	UnitCost          int64   `json:"unit_cost"`
	Subtotal          int64   `json:"subtotal"`
}

// PurchaseReceiptItemDTO represents an item line inside a receipt.
type PurchaseReceiptItemDTO struct {
	ID               string  `json:"id"`
	PurchaseItemID   string  `json:"purchase_item_id"`
	ProductID        string  `json:"product_id"`
	ProductName      string  `json:"product_name"`
	SKU              *string `json:"sku"`
	Unit             string  `json:"unit"`
	QuantityReceived string  `json:"quantity_received"`
}

// PurchaseReceiptDTO represents a goods receipt record.
type PurchaseReceiptDTO struct {
	ID             string                   `json:"id"`
	PurchaseID     string                   `json:"purchase_id"`
	ReceiptNumber  string                   `json:"receipt_number"`
	ReceivedAt     time.Time                `json:"received_at"`
	Notes          *string                  `json:"notes"`
	ReceivedByName string                   `json:"received_by_name"`
	Items          []PurchaseReceiptItemDTO `json:"items"`
}

// PurchasePaymentDTO represents a manual payment to supplier.
type PurchasePaymentDTO struct {
	ID              string    `json:"id"`
	PurchaseID      string    `json:"purchase_id"`
	PaymentDate     time.Time `json:"payment_date"`
	Amount          int64     `json:"amount"`
	PaymentMethod   string    `json:"payment_method"`
	ReferenceNumber *string   `json:"reference_number"`
	Notes           *string   `json:"notes"`
	CreatedByName   string    `json:"created_by_name"`
	CreatedAt       time.Time `json:"created_at"`
}

// PurchaseListItemDTO represents a row in the purchase list.
type PurchaseListItemDTO struct {
	ID              string    `json:"id"`
	BusinessID      string    `json:"business_id"`
	SupplierID      string    `json:"supplier_id"`
	SupplierName    string    `json:"supplier_name"`
	PurchaseNumber  string    `json:"purchase_number"`
	PurchaseDate    time.Time `json:"purchase_date"`
	Status          string    `json:"status"`
	PaymentStatus   string    `json:"payment_status"`
	Subtotal        int64     `json:"subtotal"`
	GrandTotal      int64     `json:"grand_total"`
	PaidAmount      int64     `json:"paid_amount"`
	RemainingAmount int64     `json:"remaining_amount"`
	ItemCount       int64     `json:"item_count"`
	CreatedByName   string    `json:"created_by_name"`
	CreatedAt       time.Time `json:"created_at"`
}

// PurchaseDetailDTO represents full purchase details including items, receipts, and payments.
type PurchaseDetailDTO struct {
	ID              string               `json:"id"`
	BusinessID      string               `json:"business_id"`
	StoreID         string               `json:"store_id"`
	SupplierID      string               `json:"supplier_id"`
	SupplierName    string               `json:"supplier_name"`
	SupplierCode    string               `json:"supplier_code"`
	SupplierPhone   *string              `json:"supplier_phone"`
	PurchaseNumber  string               `json:"purchase_number"`
	PurchaseDate    time.Time            `json:"purchase_date"`
	Status          string               `json:"status"`
	PaymentStatus   string               `json:"payment_status"`
	Subtotal        int64                `json:"subtotal"`
	GrandTotal      int64                `json:"grand_total"`
	PaidAmount      int64                `json:"paid_amount"`
	RemainingAmount int64                `json:"remaining_amount"`
	Notes           *string              `json:"notes"`
	CreatedByName   string               `json:"created_by_name"`
	CancelledAt     *time.Time           `json:"cancelled_at,omitempty"`
	CancelReason    *string              `json:"cancel_reason,omitempty"`
	Items           []PurchaseItemDTO    `json:"items"`
	Receipts        []PurchaseReceiptDTO `json:"receipts"`
	Payments        []PurchasePaymentDTO `json:"payments"`
	CreatedAt       time.Time            `json:"created_at"`
	UpdatedAt       time.Time            `json:"updated_at"`
}

// SupplierPurchaseSummaryDTO summarizes non-cancelled purchases for a supplier.
type SupplierPurchaseSummaryDTO struct {
	TotalPurchasesCount int64 `json:"total_purchases_count"`
	TotalPurchaseAmount int64 `json:"total_purchase_amount"`
	TotalPaidAmount     int64 `json:"total_paid_amount"`
}

// ListQuery holds filtering and pagination parameters.
type ListQuery struct {
	StoreID    string
	SupplierID string
	Status     string
	StartDate  string
	EndDate    string
	Search     string
	Page       int
	Limit      int
}
