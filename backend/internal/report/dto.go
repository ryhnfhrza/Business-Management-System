package report

import "time"

// FinancialSummaryResponse represents the core financial overview metrics.
type FinancialSummaryResponse struct {
	Period              string            `json:"period"`
	StartDate           string            `json:"start_date"`
	EndDate             string            `json:"end_date"`
	NetSales            int64             `json:"net_sales"`
	OtherIncome         int64             `json:"other_income"`
	TotalRevenue        int64             `json:"total_revenue"`
	TotalExpenses       int64             `json:"total_expenses"`
	EstimatedNetProfit  int64             `json:"estimated_net_profit"`
	TotalTax            int64             `json:"total_tax"`
	CompletedSalesCount int64             `json:"completed_sales_count"`
	VoidedSalesCount    int64             `json:"voided_sales_count"`
	IncomeCount         int64             `json:"income_count"`
	ExpenseCount        int64             `json:"expense_count"`
	Comparison          *PeriodComparison `json:"comparison,omitempty"`
	Disclaimer          string            `json:"disclaimer"`
}

// PeriodComparison compares the current period with the immediately preceding period.
type PeriodComparison struct {
	PreviousNetSales           int64   `json:"previous_net_sales"`
	PreviousTotalRevenue       int64   `json:"previous_total_revenue"`
	PreviousTotalExpenses      int64   `json:"previous_total_expenses"`
	PreviousEstimatedNetProfit int64   `json:"previous_estimated_net_profit"`
	NetSalesChangePct          float64 `json:"net_sales_change_pct"`
	TotalRevenueChangePct      float64 `json:"total_revenue_change_pct"`
	TotalExpensesChangePct     float64 `json:"total_expenses_change_pct"`
	NetProfitChangePct         float64 `json:"net_profit_change_pct"`
}

// TrendPoint represents daily financial metrics for charts.
type TrendPoint struct {
	Date        string `json:"date"`
	NetSales    int64  `json:"net_sales"`
	GrandTotal  int64  `json:"grand_total"`
	OtherIncome int64  `json:"other_income"`
	Expenses    int64  `json:"expenses"`
}

// CategoryBreakdownItem represents income or expense totals grouped by category.
type CategoryBreakdownItem struct {
	CategoryID   string  `json:"category_id"`
	CategoryName string  `json:"category_name"`
	EntryCount   int64   `json:"entry_count"`
	TotalAmount  int64   `json:"total_amount"`
	Percentage   float64 `json:"percentage"`
}

// PaymentMethodItem represents active sales payments grouped by payment method.
type PaymentMethodItem struct {
	Code         string  `json:"code"`
	Name         string  `json:"name"`
	PaymentCount int64   `json:"payment_count"`
	TotalAmount  int64   `json:"total_amount"`
	Percentage   float64 `json:"percentage"`
}

// TopProductItem represents best-selling products in a period.
type TopProductItem struct {
	ProductID    string `json:"product_id"`
	ProductName  string `json:"product_name"`
	SKU          string `json:"sku"`
	QuantitySold string `json:"quantity_sold"`
	TotalSales   int64  `json:"total_sales"`
}

// LowStockItem represents a low-stock product on the dashboard.
type LowStockItem struct {
	ProductID    string `json:"product_id"`
	ProductName  string `json:"product_name"`
	SKU          string `json:"sku"`
	Unit         string `json:"unit"`
	Quantity     string `json:"quantity"`
	MinimumStock string `json:"minimum_stock"`
}

// LowStockSummary summarizes low-stock and out-of-stock products.
type LowStockSummary struct {
	TotalProducts   int64          `json:"total_products"`
	LowStockCount   int64          `json:"low_stock_count"`
	OutOfStockCount int64          `json:"out_of_stock_count"`
	Items           []LowStockItem `json:"items"`
}

// RecentSaleItem represents a concise recent sale on the dashboard.
type RecentSaleItem struct {
	ID                string    `json:"id"`
	TransactionNumber string    `json:"transaction_number"`
	CashierName       string    `json:"cashier_name"`
	GrandTotal        int64     `json:"grand_total"`
	Status            string    `json:"status"`
	CreatedAt         time.Time `json:"created_at"`
}

// RecentFinanceItem represents a concise recent income or expense on the dashboard.
type RecentFinanceItem struct {
	ID             string    `json:"id"`
	DocumentNumber string    `json:"document_number"`
	CategoryName   string    `json:"category_name"`
	Description    string    `json:"description"`
	Amount         int64     `json:"amount"`
	EntryDate      time.Time `json:"entry_date"`
	Status         string    `json:"status"`
}

// DashboardSummaryResponse aggregates everything needed for the Owner financial dashboard.
type DashboardSummaryResponse struct {
	Summary                   FinancialSummaryResponse `json:"summary"`
	SalesTrend                []TrendPoint             `json:"sales_trend"`
	ExpenseByCategory         []CategoryBreakdownItem  `json:"expense_by_category"`
	PaymentMethodDistribution []PaymentMethodItem      `json:"payment_method_distribution"`
	TopSellingProducts        []TopProductItem         `json:"top_selling_products"`
	LowStockSummary           LowStockSummary          `json:"low_stock_summary"`
	RecentSales               []RecentSaleItem         `json:"recent_sales"`
	RecentIncomes             []RecentFinanceItem      `json:"recent_incomes"`
	RecentExpenses            []RecentFinanceItem      `json:"recent_expenses"`
}

// SalesReportResponse represents detailed sales reporting.
type SalesReportResponse struct {
	Period                  string              `json:"period"`
	StartDate               string              `json:"start_date"`
	EndDate                 string              `json:"end_date"`
	TotalTransactions       int64               `json:"total_transactions"`
	CompletedCount          int64               `json:"completed_count"`
	VoidedCount             int64               `json:"voided_count"`
	GrossSubtotal           int64               `json:"gross_subtotal"`
	TotalDiscount           int64               `json:"total_discount"`
	NetSales                int64               `json:"net_sales"`
	TotalTax                int64               `json:"total_tax"`
	GrandTotal              int64               `json:"grand_total"`
	AverageTransactionValue int64               `json:"average_transaction_value"`
	TotalItemsSold          string              `json:"total_items_sold"`
	SalesByDay              []TrendPoint        `json:"sales_by_day"`
	SalesByPaymentMethod    []PaymentMethodItem `json:"sales_by_payment_method"`
	BestSellingProducts     []TopProductItem    `json:"best_selling_products"`
}

// IncomeReportResponse represents manual income reporting.
type IncomeReportResponse struct {
	Period      string                  `json:"period"`
	StartDate   string                  `json:"start_date"`
	EndDate     string                  `json:"end_date"`
	TotalCount  int64                   `json:"total_count"`
	TotalAmount int64                   `json:"total_amount"`
	ByCategory  []CategoryBreakdownItem `json:"by_category"`
}

// ExpenseReportResponse represents expense reporting.
type ExpenseReportResponse struct {
	Period      string                  `json:"period"`
	StartDate   string                  `json:"start_date"`
	EndDate     string                  `json:"end_date"`
	TotalCount  int64                   `json:"total_count"`
	TotalAmount int64                   `json:"total_amount"`
	ByCategory  []CategoryBreakdownItem `json:"by_category"`
}

// ProfitLossRevenue groups revenue lines in the P&L report.
type ProfitLossRevenue struct {
	NetSales     int64 `json:"net_sales"`
	OtherIncome  int64 `json:"other_income"`
	TotalRevenue int64 `json:"total_revenue"`
}

// ProfitLossExpenses groups expense lines in the P&L report.
type ProfitLossExpenses struct {
	TotalExpenses int64                   `json:"total_expenses"`
	ByCategory    []CategoryBreakdownItem `json:"by_category"`
}

// ProfitLossReportResponse represents the simple P&L report.
type ProfitLossReportResponse struct {
	Period             string             `json:"period"`
	StartDate          string             `json:"start_date"`
	EndDate            string             `json:"end_date"`
	Revenue            ProfitLossRevenue  `json:"revenue"`
	EstimatedCOGS      int64              `json:"estimated_cogs"`
	GrossProfit        int64              `json:"gross_profit"`
	GrossMarginPct     float64            `json:"gross_margin_pct"`
	Expenses           ProfitLossExpenses `json:"expenses"`
	EstimatedNetProfit int64              `json:"estimated_net_profit"`
	TotalTaxCollected  int64              `json:"total_tax_collected"`
	Disclaimer         string             `json:"disclaimer"`
}
