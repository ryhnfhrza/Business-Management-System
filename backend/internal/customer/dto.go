package customer

import "time"

// CustomerDTO represents a business customer.
type CustomerDTO struct {
	ID           string    `json:"id"`
	BusinessID   string    `json:"business_id"`
	CustomerCode string    `json:"customer_code"`
	Name         string    `json:"name"`
	Phone        *string   `json:"phone"`
	Email        *string   `json:"email"`
	Address      *string   `json:"address"`
	Notes        *string   `json:"notes"`
	IsActive     bool      `json:"is_active"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// POSCustomerDTO represents a lightweight active customer for POS selection.
type POSCustomerDTO struct {
	ID           string  `json:"id"`
	CustomerCode string  `json:"customer_code"`
	Name         string  `json:"name"`
	Phone        *string `json:"phone"`
	Email        *string `json:"email"`
}

// CreateCustomerRequest represents input for creating a customer.
type CreateCustomerRequest struct {
	Name    string  `json:"name"`
	Phone   *string `json:"phone"`
	Email   *string `json:"email"`
	Address *string `json:"address"`
	Notes   *string `json:"notes"`
}

// UpdateCustomerRequest represents input for updating a customer.
type UpdateCustomerRequest struct {
	Name    string  `json:"name"`
	Phone   *string `json:"phone"`
	Email   *string `json:"email"`
	Address *string `json:"address"`
	Notes   *string `json:"notes"`
}

// UpdateStatusRequest represents input for activating or deactivating a customer.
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

// CustomerSaleItemDTO represents a transaction belonging to a customer.
type CustomerSaleItemDTO struct {
	ID                string    `json:"id"`
	TransactionNumber string    `json:"transaction_number"`
	CreatedAt         time.Time `json:"created_at"`
	GrandTotal        int64     `json:"grand_total"`
	Status            string    `json:"status"`
	CashierName       string    `json:"cashier_name"`
	ItemCount         int64     `json:"item_count"`
}

// CustomerSummaryDTO represents non-credit summary metrics of a customer.
type CustomerSummaryDTO struct {
	CustomerID              string     `json:"customer_id"`
	ActiveTransactionsCount int64      `json:"active_transactions_count"`
	VoidedTransactionsCount int64      `json:"voided_transactions_count"`
	TotalActiveSpent        int64      `json:"total_active_spent"`
	LastTransactionAt       *time.Time `json:"last_transaction_at"`
}
