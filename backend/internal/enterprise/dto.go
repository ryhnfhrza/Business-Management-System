package enterprise

import "time"

// --- Cash & Bank Accounts ---

type CashAccountDTO struct {
	ID             string    `json:"id"`
	BusinessID     string    `json:"business_id"`
	StoreID        *string   `json:"store_id,omitempty"`
	StoreName      string    `json:"store_name"`
	Name           string    `json:"name"`
	AccountType    string    `json:"account_type"`
	AccountNumber  string    `json:"account_number"`
	CurrentBalance int64     `json:"current_balance"`
	IsActive       bool      `json:"is_active"`
	CreatedAt      time.Time `json:"created_at"`
}

type AccountMutationDTO struct {
	ID            string    `json:"id"`
	AccountID     string    `json:"account_id"`
	MutationType  string    `json:"mutation_type"`
	Amount        int64     `json:"amount"`
	BalanceBefore int64     `json:"balance_before"`
	BalanceAfter  int64     `json:"balance_after"`
	ReferenceType string    `json:"reference_type"`
	Notes         string    `json:"notes"`
	CreatedByName string    `json:"created_by_name"`
	CreatedAt     time.Time `json:"created_at"`
}

type CreateCashAccountRequest struct {
	StoreID        string `json:"store_id,omitempty"`
	Name           string `json:"name"`
	AccountType    string `json:"account_type"`
	AccountNumber  string `json:"account_number,omitempty"`
	OpeningBalance int64  `json:"opening_balance"`
}

type TransferAccountRequest struct {
	FromAccountID string `json:"from_account_id"`
	ToAccountID   string `json:"to_account_id"`
	Amount        int64  `json:"amount"`
	Notes         string `json:"notes,omitempty"`
}

// --- Branch Budgets & Targets ---

type StoreBudgetDTO struct {
	ID                string  `json:"id"`
	StoreID           string  `json:"store_id"`
	StoreName         string  `json:"store_name"`
	StoreCode         string  `json:"store_code"`
	BudgetMonth       string  `json:"budget_month"`
	RevenueTarget     int64   `json:"revenue_target"`
	ExpenseBudget     int64   `json:"expense_budget"`
	ActualRevenue     int64   `json:"actual_revenue"`
	ActualExpense     int64   `json:"actual_expense"`
	RevenueAchievePct float64 `json:"revenue_achieve_pct"`
	ExpenseUsagePct   float64 `json:"expense_usage_pct"`
	Notes             string  `json:"notes"`
}

type UpsertStoreBudgetRequest struct {
	StoreID       string `json:"store_id"`
	BudgetMonth   string `json:"budget_month"`
	RevenueTarget int64  `json:"revenue_target"`
	ExpenseBudget int64  `json:"expense_budget"`
	Notes         string `json:"notes,omitempty"`
}

// --- Cashier Shifts ---

type CashierShiftDTO struct {
	ID                string     `json:"id"`
	StoreID           string     `json:"store_id"`
	StoreName         string     `json:"store_name"`
	CashierID         string     `json:"cashier_id"`
	CashierName       string     `json:"cashier_name"`
	Status            string     `json:"status"`
	OpeningCash       int64      `json:"opening_cash"`
	ExpectedCash      int64      `json:"expected_cash"`
	ActualCash        *int64     `json:"actual_cash,omitempty"`
	CashDifference    *int64     `json:"cash_difference,omitempty"`
	TotalCashSales    int64      `json:"total_cash_sales"`
	TotalNonCashSales int64      `json:"total_non_cash_sales"`
	TotalCashIn       int64      `json:"total_cash_in"`
	TotalCashDrop     int64      `json:"total_cash_drop"`
	TotalCashOut      int64      `json:"total_cash_out"`
	TransactionCount  int        `json:"transaction_count"`
	DepositAccountID  *string    `json:"deposit_account_id,omitempty"`
	Notes             string     `json:"notes"`
	OpenedAt          time.Time  `json:"opened_at"`
	ClosedAt          *time.Time `json:"closed_at,omitempty"`
}

type ShiftCashMovementDTO struct {
	ID                string    `json:"id"`
	ShiftID           string    `json:"shift_id"`
	MovementType      string    `json:"movement_type"`
	Amount            int64     `json:"amount"`
	TargetAccountID   *string   `json:"target_account_id,omitempty"`
	TargetAccountName string    `json:"target_account_name,omitempty"`
	Notes             string    `json:"notes"`
	CreatedByName     string    `json:"created_by_name"`
	CreatedAt         time.Time `json:"created_at"`
}

type RecordShiftCashMovementRequest struct {
	MovementType    string `json:"movement_type"`
	Amount          int64  `json:"amount"`
	TargetAccountID string `json:"target_account_id,omitempty"`
	Notes           string `json:"notes,omitempty"`
}

type OpenShiftRequest struct {
	StoreID     string `json:"store_id,omitempty"`
	OpeningCash int64  `json:"opening_cash"`
	Notes       string `json:"notes,omitempty"`
}

type CloseShiftRequest struct {
	ActualCash       int64  `json:"actual_cash"`
	DepositAccountID string `json:"deposit_account_id,omitempty"`
	Notes            string `json:"notes,omitempty"`
}

// --- Promotions ---

type PromotionDTO struct {
	ID              string  `json:"id"`
	StoreID         *string `json:"store_id,omitempty"`
	StoreName       string  `json:"store_name,omitempty"`
	Code            *string `json:"code,omitempty"`
	Name            string  `json:"name"`
	PromoType       string  `json:"promo_type"`
	DiscountValue   int64   `json:"discount_value"`
	MinPurchase     int64   `json:"min_purchase"`
	MaxDiscount     *int64  `json:"max_discount,omitempty"`
	BundleProductID *string `json:"bundle_product_id,omitempty"`
	BundleProduct   string  `json:"bundle_product_name,omitempty"`
	BundleMinQty    *string `json:"bundle_min_qty,omitempty"`
	BundlePrice     *int64  `json:"bundle_price,omitempty"`
	ApplicableDays  string  `json:"applicable_days"`
	StartDate       string  `json:"start_date"`
	EndDate         string  `json:"end_date"`
	UsageLimit      *int    `json:"usage_limit,omitempty"`
	UsedCount       int     `json:"used_count"`
	IsActive        bool    `json:"is_active"`
}

type CreatePromotionRequest struct {
	StoreID         string `json:"store_id,omitempty"`
	Code            string `json:"code,omitempty"`
	Name            string `json:"name"`
	PromoType       string `json:"promo_type"`
	DiscountValue   int64  `json:"discount_value"`
	MinPurchase     int64  `json:"min_purchase"`
	MaxDiscount     *int64 `json:"max_discount,omitempty"`
	BundleProductID string `json:"bundle_product_id,omitempty"`
	BundleMinQty    string `json:"bundle_min_qty,omitempty"`
	BundlePrice     *int64 `json:"bundle_price,omitempty"`
	ApplicableDays  string `json:"applicable_days,omitempty"`
	StartDate       string `json:"start_date"`
	EndDate         string `json:"end_date"`
	UsageLimit      *int   `json:"usage_limit,omitempty"`
}

type ValidatePromoRequest struct {
	Code     string `json:"code"`
	Subtotal int64  `json:"subtotal"`
	StoreID  string `json:"store_id,omitempty"`
}

type ValidatePromoResponse struct {
	PromotionID    string `json:"promotion_id"`
	Code           string `json:"code"`
	Name           string `json:"name"`
	PromoType      string `json:"promo_type"`
	DiscountAmount int64  `json:"discount_amount"`
}

// --- Loyalty ---

type LoyaltySettingsDTO struct {
	BusinessID          string `json:"business_id"`
	IsEnabled           bool   `json:"is_enabled"`
	EarnAmountPerPoint  int64  `json:"earn_amount_per_point"`
	RedeemValuePerPoint int64  `json:"redeem_value_per_point"`
	SilverMinPoints     int    `json:"silver_min_points"`
	GoldMinPoints       int    `json:"gold_min_points"`
	PlatinumMinPoints   int    `json:"platinum_min_points"`
}

type CustomerLoyaltyDTO struct {
	CustomerID     string `json:"customer_id"`
	CustomerName   string `json:"customer_name"`
	Phone          string `json:"phone"`
	LoyaltyPoints  int    `json:"loyalty_points"`
	LifetimePoints int    `json:"lifetime_points"`
	LoyaltyTier    string `json:"loyalty_tier"`
}

// --- Inventory Batches ---

type InventoryBatchDTO struct {
	ID           string `json:"id"`
	StoreID      string `json:"store_id"`
	StoreName    string `json:"store_name"`
	ProductID    string `json:"product_id"`
	ProductName  string `json:"product_name"`
	SKU          string `json:"sku"`
	Unit         string `json:"unit"`
	BatchNumber  string `json:"batch_number"`
	ExpiryDate   string `json:"expiry_date"`
	Quantity     string `json:"quantity"`
	DaysToExpiry int    `json:"days_to_expiry"`
	ExpiryStatus string `json:"expiry_status"`
	Notes        string `json:"notes"`
}

type CreateBatchRequest struct {
	StoreID     string `json:"store_id,omitempty"`
	ProductID   string `json:"product_id"`
	BatchNumber string `json:"batch_number"`
	ExpiryDate  string `json:"expiry_date"`
	Quantity    string `json:"quantity"`
	Notes       string `json:"notes,omitempty"`
}

// --- Branch Cashier Schedules ---

type CashierScheduleDTO struct {
	ID        string `json:"id"`
	StoreID   string `json:"store_id"`
	StoreName string `json:"store_name"`
	UserID    string `json:"user_id"`
	UserName  string `json:"user_name"`
	ShiftDate string `json:"shift_date"`
	ShiftName string `json:"shift_name"`
	StartTime string `json:"start_time"`
	EndTime   string `json:"end_time"`
	Status    string `json:"status"`
	Notes     string `json:"notes"`
}

type CreateScheduleRequest struct {
	StoreID   string `json:"store_id,omitempty"`
	UserID    string `json:"user_id"`
	ShiftDate string `json:"shift_date"`
	ShiftName string `json:"shift_name"`
	StartTime string `json:"start_time"`
	EndTime   string `json:"end_time"`
	Notes     string `json:"notes,omitempty"`
}

type BranchStaffDTO struct {
	MembershipID string `json:"membership_id"`
	UserID       string `json:"user_id"`
	Name         string `json:"name"`
	Email        string `json:"email"`
	Role         string `json:"role"`
	Status       string `json:"status"`
}

// --- Consignments (Optional Module) ---

type ConsignmentItemDTO struct {
	ID              string `json:"id"`
	ProductID       string `json:"product_id"`
	ProductName     string `json:"product_name"`
	SKU             string `json:"sku"`
	Unit            string `json:"unit"`
	QtyReceived     string `json:"qty_received"`
	QtySold         string `json:"qty_sold"`
	QtyReturned     string `json:"qty_returned"`
	UnitCost        int64  `json:"unit_cost"`
	SubtotalSettled int64  `json:"subtotal_settled"`
}

type ConsignmentDTO struct {
	ID                string               `json:"id"`
	StoreID           string               `json:"store_id"`
	StoreName         string               `json:"store_name"`
	SupplierID        string               `json:"supplier_id"`
	SupplierName      string               `json:"supplier_name"`
	ConsignmentNumber string               `json:"consignment_number"`
	Status            string               `json:"status"`
	Notes             string               `json:"notes"`
	CreatedByName     string               `json:"created_by_name"`
	CreatedAt         time.Time            `json:"created_at"`
	Items             []ConsignmentItemDTO `json:"items"`
}

type CreateConsignmentItemInput struct {
	ProductID string `json:"product_id"`
	Quantity  string `json:"quantity"`
	UnitCost  int64  `json:"unit_cost"`
}

type CreateConsignmentRequest struct {
	StoreID    string                       `json:"store_id,omitempty"`
	SupplierID string                       `json:"supplier_id"`
	Notes      string                       `json:"notes,omitempty"`
	Items      []CreateConsignmentItemInput `json:"items"`
}

type SettleConsignmentItemInput struct {
	ItemID      string `json:"item_id"`
	QtySold     string `json:"qty_sold"`
	QtyReturned string `json:"qty_returned"`
}

type SettleConsignmentRequest struct {
	Items         []SettleConsignmentItemInput `json:"items"`
	CashAccountID string                       `json:"cash_account_id,omitempty"`
	Notes         string                       `json:"notes,omitempty"`
}
