package pos

import "time"

// PaymentMethodDTO represents an available manual payment method.
type PaymentMethodDTO struct {
	ID         string `json:"id"`
	BusinessID string `json:"business_id"`
	Code       string `json:"code"`
	Name       string `json:"name"`
	Status     string `json:"status"`
}

// POSProductDTO represents an active product with primary-store stock for the POS catalog.
type POSProductDTO struct {
	ID            string  `json:"id"`
	BusinessID    string  `json:"business_id"`
	CategoryID    *string `json:"category_id"`
	CategoryName  *string `json:"category_name,omitempty"`
	Name          string  `json:"name"`
	SKU           *string `json:"sku"`
	Barcode       *string `json:"barcode"`
	ImageURL      *string `json:"image_url"`
	SellingPrice  int64   `json:"selling_price"`
	Unit          string  `json:"unit"`
	MinimumStock  string  `json:"minimum_stock"`
	StockQuantity string  `json:"stock_quantity"`
}

// CheckoutItemInput represents a single cart line item sent to POST /pos/checkout.
type CheckoutItemInput struct {
	ProductID      string `json:"product_id"`
	Quantity       string `json:"quantity"`
	DiscountAmount int64  `json:"discount_amount"`
}

// CheckoutPaymentInput represents a single payment line in POST /pos/checkout.
type CheckoutPaymentInput struct {
	PaymentMethodID string  `json:"payment_method_id"`
	Amount          int64   `json:"amount"`
	CashReceived    *int64  `json:"cash_received"`
	ReferenceNumber *string `json:"reference_number"`
	Notes           *string `json:"notes"`
}

// CheckoutRequest is the payload for POST /pos/checkout.
type CheckoutRequest struct {
	StoreID       string                 `json:"store_id,omitempty"`
	CustomerID    *string                `json:"customer_id,omitempty"`
	ShiftID       *string                `json:"shift_id,omitempty"`
	PromoCode     *string                `json:"promo_code,omitempty"`
	RedeemPoints  int                    `json:"redeem_points,omitempty"`
	DiscountType  string                 `json:"discount_type"`
	DiscountValue string                 `json:"discount_value"`
	Notes         string                 `json:"notes,omitempty"`
	Items         []CheckoutItemInput    `json:"items"`
	Payments      []CheckoutPaymentInput `json:"payments"`
}

// VoidItemInput specifies per-item restock decision on void.
type VoidItemInput struct {
	SaleItemID string `json:"sale_item_id"`
	Restock    bool   `json:"restock"`
}

// VoidSaleRequest is the payload for POST /transactions/{transaction_id}/void.
type VoidSaleRequest struct {
	Reason string          `json:"reason"`
	Items  []VoidItemInput `json:"items"`
}

// SaleItemDTO represents a transaction item snapshot.
type SaleItemDTO struct {
	ID                   string  `json:"id"`
	SaleID               string  `json:"sale_id"`
	ProductID            string  `json:"product_id"`
	ProductNameSnapshot  string  `json:"product_name_snapshot"`
	SKUSnapshot          *string `json:"sku_snapshot"`
	UnitSnapshot         string  `json:"unit_snapshot"`
	Quantity             string  `json:"quantity"`
	SellingPriceSnapshot int64   `json:"selling_price_snapshot"`
	CostPriceSnapshot    int64   `json:"cost_price_snapshot"`
	DiscountAmount       int64   `json:"discount_amount"`
	Subtotal             int64   `json:"subtotal"`
	IsRestocked          *bool   `json:"is_restocked"`
}

// PaymentDTO represents a recorded payment line.
type PaymentDTO struct {
	ID                string  `json:"id"`
	PaymentMethodID   string  `json:"payment_method_id"`
	PaymentMethodCode string  `json:"payment_method_code"`
	PaymentMethodName string  `json:"payment_method_name"`
	Amount            int64   `json:"amount"`
	CashReceived      *int64  `json:"cash_received"`
	ChangeAmount      int64   `json:"change_amount"`
	ReferenceNumber   *string `json:"reference_number"`
	Notes             *string `json:"notes"`
	Status            string  `json:"status"`
}

// SaleSummaryDTO represents a row in the transaction history list.
type SaleSummaryDTO struct {
	ID                    string    `json:"id"`
	BusinessID            string    `json:"business_id"`
	StoreID               string    `json:"store_id"`
	CashierID             string    `json:"cashier_id"`
	CashierName           string    `json:"cashier_name"`
	CustomerID            *string   `json:"customer_id,omitempty"`
	CustomerName          *string   `json:"customer_name,omitempty"`
	TransactionNumber     string    `json:"transaction_number"`
	ItemCount             int64     `json:"item_count"`
	Subtotal              int64     `json:"subtotal"`
	DiscountAmount        int64     `json:"discount_amount"`
	TaxPercentageSnapshot string    `json:"tax_percentage_snapshot"`
	TaxAmount             int64     `json:"tax_amount"`
	GrandTotal            int64     `json:"grand_total"`
	Status                string    `json:"status"`
	CreatedAt             time.Time `json:"created_at"`
}

// SaleDetailDTO represents the full transaction detail and receipt data.
type SaleDetailDTO struct {
	ID                    string        `json:"id"`
	BusinessID            string        `json:"business_id"`
	BusinessName          string        `json:"business_name"`
	BusinessAddress       string        `json:"business_address,omitempty"`
	BusinessPhone         string        `json:"business_phone,omitempty"`
	StoreID               string        `json:"store_id"`
	StoreName             string        `json:"store_name"`
	CashierID             string        `json:"cashier_id"`
	CashierName           string        `json:"cashier_name"`
	CustomerID            *string       `json:"customer_id,omitempty"`
	CustomerName          *string       `json:"customer_name,omitempty"`
	CustomerPhone         *string       `json:"customer_phone,omitempty"`
	TransactionNumber     string        `json:"transaction_number"`
	Subtotal              int64         `json:"subtotal"`
	DiscountAmount        int64         `json:"discount_amount"`
	TaxPercentageSnapshot string        `json:"tax_percentage_snapshot"`
	TaxAmount             int64         `json:"tax_amount"`
	GrandTotal            int64         `json:"grand_total"`
	TotalPaid             int64         `json:"total_paid"`
	TotalChange           int64         `json:"total_change"`
	Notes                 string        `json:"notes,omitempty"`
	Status                string        `json:"status"`
	VoidedAt              *time.Time    `json:"voided_at,omitempty"`
	VoidedByName          *string       `json:"voided_by_name,omitempty"`
	VoidReason            *string       `json:"void_reason,omitempty"`
	Items                 []SaleItemDTO `json:"items"`
	Payments              []PaymentDTO  `json:"payments"`
	CreatedAt             time.Time     `json:"created_at"`
}

// ListSalesQuery holds filtering and pagination parameters for sales history.
type ListSalesQuery struct {
	StoreID   string
	Search    string
	CashierID string
	Status    string
	StartDate string
	EndDate   string
	SortDir   string
	Page      int
	Limit     int
}
