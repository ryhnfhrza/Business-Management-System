package finance

import "time"

// CategoryDTO represents an income or expense category.
type CategoryDTO struct {
	ID         string    `json:"id"`
	BusinessID string    `json:"business_id"`
	Name       string    `json:"name"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
}

// CreateCategoryRequest creates a finance category.
type CreateCategoryRequest struct {
	Name string `json:"name"`
}

// UpdateCategoryRequest updates a finance category.
type UpdateCategoryRequest struct {
	Name   string `json:"name"`
	Status string `json:"status"`
}

// CreateIncomeRequest creates a manual income entry.
type CreateIncomeRequest struct {
	StoreID       *string `json:"store_id"`
	CategoryID    *string `json:"category_id"`
	Amount        int64   `json:"amount"`
	Description   string  `json:"description"`
	IncomeDate    string  `json:"income_date"`
	PaymentMethod *string `json:"payment_method"`
	CashAccountID *string `json:"cash_account_id"`
}

// UpdateIncomeRequest updates a manual income entry.
type UpdateIncomeRequest struct {
	StoreID       *string `json:"store_id"`
	CategoryID    *string `json:"category_id"`
	Amount        int64   `json:"amount"`
	Description   string  `json:"description"`
	IncomeDate    string  `json:"income_date"`
	PaymentMethod *string `json:"payment_method"`
	CashAccountID *string `json:"cash_account_id"`
}

// IncomeDTO represents a manual income record.
type IncomeDTO struct {
	ID            string    `json:"id"`
	BusinessID    string    `json:"business_id"`
	StoreID       *string   `json:"store_id"`
	CategoryID    *string   `json:"category_id"`
	CategoryName  *string   `json:"category_name,omitempty"`
	IncomeNumber  string    `json:"income_number"`
	SourceType    string    `json:"source_type"`
	Amount        int64     `json:"amount"`
	Description   string    `json:"description"`
	IncomeDate    string    `json:"income_date"`
	PaymentMethod *string   `json:"payment_method"`
	CashAccountID *string   `json:"cash_account_id"`
	Status        string    `json:"status"`
	CreatedBy     string    `json:"created_by"`
	CreatedByName string    `json:"created_by_name"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// CreateExpenseRequest creates an expense entry.
type CreateExpenseRequest struct {
	StoreID       *string `json:"store_id"`
	CategoryID    string  `json:"category_id"`
	Amount        int64   `json:"amount"`
	Description   string  `json:"description"`
	ExpenseDate   string  `json:"expense_date"`
	PaymentMethod *string `json:"payment_method"`
	CashAccountID *string `json:"cash_account_id"`
	AttachmentURL *string `json:"attachment_url"`
}

// UpdateExpenseRequest updates an expense entry.
type UpdateExpenseRequest struct {
	StoreID       *string `json:"store_id"`
	CategoryID    string  `json:"category_id"`
	Amount        int64   `json:"amount"`
	Description   string  `json:"description"`
	ExpenseDate   string  `json:"expense_date"`
	PaymentMethod *string `json:"payment_method"`
	CashAccountID *string `json:"cash_account_id"`
	AttachmentURL *string `json:"attachment_url"`
}

// ExpenseDTO represents an expense record.
type ExpenseDTO struct {
	ID            string    `json:"id"`
	BusinessID    string    `json:"business_id"`
	StoreID       *string   `json:"store_id"`
	CategoryID    string    `json:"category_id"`
	CategoryName  string    `json:"category_name"`
	ExpenseNumber string    `json:"expense_number"`
	Amount        int64     `json:"amount"`
	Description   string    `json:"description"`
	ExpenseDate   string    `json:"expense_date"`
	PaymentMethod *string   `json:"payment_method"`
	CashAccountID *string   `json:"cash_account_id"`
	AttachmentURL *string   `json:"attachment_url"`
	Status        string    `json:"status"`
	CreatedBy     string    `json:"created_by"`
	CreatedByName string    `json:"created_by_name"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// ListQuery holds common filter parameters for incomes and expenses.
type ListQuery struct {
	StoreID    string
	CategoryID string
	Status     string
	StartDate  string
	EndDate    string
	Search     string
	Page       int
	Limit      int
}
