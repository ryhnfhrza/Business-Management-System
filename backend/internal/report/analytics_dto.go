package report

import "time"

// ProductPerformanceItem represents aggregated product sales metrics.
type ProductPerformanceItem struct {
	ProductID        string `json:"product_id"`
	ProductName      string `json:"product_name"`
	SKU              string `json:"sku"`
	CategoryName     string `json:"category_name"`
	QuantitySold     string `json:"quantity_sold"`
	TotalSales       int64  `json:"total_sales"`
	TransactionCount int64  `json:"transaction_count"`
}

// CategorySalesItem represents category contribution to sales.
type CategorySalesItem struct {
	CategoryID       string  `json:"category_id"`
	CategoryName     string  `json:"category_name"`
	QuantitySold     string  `json:"quantity_sold"`
	TotalSales       int64   `json:"total_sales"`
	TransactionCount int64   `json:"transaction_count"`
	Percentage       float64 `json:"percentage"`
}

// ProductPerformanceResponse holds best-selling, least-selling, and category breakdown.
type ProductPerformanceResponse struct {
	Period       string                   `json:"period"`
	StartDate    string                   `json:"start_date"`
	EndDate      string                   `json:"end_date"`
	BestSelling  []ProductPerformanceItem `json:"best_selling"`
	LeastSelling []ProductPerformanceItem `json:"least_selling"`
	ByCategory   []CategorySalesItem      `json:"by_category"`
}

// InventoryStockItem represents current stock status of a product in a store.
type InventoryStockItem struct {
	ProductID    string `json:"product_id"`
	ProductName  string `json:"product_name"`
	SKU          string `json:"sku"`
	CategoryName string `json:"category_name"`
	StoreID      string `json:"store_id"`
	StoreName    string `json:"store_name"`
	Unit         string `json:"unit"`
	Quantity     string `json:"quantity"`
	MinimumStock string `json:"minimum_stock"`
	StockStatus  string `json:"stock_status"`
}

// InventoryAnalyticsResponse represents current stock, low stock, out of stock, and valuation limitation.
type InventoryAnalyticsResponse struct {
	TotalItems         int64                `json:"total_items"`
	LowStockCount      int64                `json:"low_stock_count"`
	OutOfStockCount    int64                `json:"out_of_stock_count"`
	Items              []InventoryStockItem `json:"items"`
	ValuationSupported bool                 `json:"valuation_supported"`
	ValuationNote      string               `json:"valuation_note"`
}

// PurchaseBySupplierItem groups purchase totals by supplier.
type PurchaseBySupplierItem struct {
	SupplierID       string `json:"supplier_id"`
	SupplierName     string `json:"supplier_name"`
	TransactionCount int64  `json:"transaction_count"`
	TotalPurchase    int64  `json:"total_purchase"`
	TotalPaid        int64  `json:"total_paid"`
	Outstanding      int64  `json:"outstanding"`
}

// PurchaseByStoreItem groups purchase totals by destination store.
type PurchaseByStoreItem struct {
	StoreID          string `json:"store_id"`
	StoreName        string `json:"store_name"`
	TransactionCount int64  `json:"transaction_count"`
	TotalPurchase    int64  `json:"total_purchase"`
	TotalPaid        int64  `json:"total_paid"`
}

// MostPurchasedProductItem represents top purchased products.
type MostPurchasedProductItem struct {
	ProductID         string `json:"product_id"`
	ProductName       string `json:"product_name"`
	SKU               string `json:"sku"`
	QuantityPurchased string `json:"quantity_purchased"`
	QuantityReceived  string `json:"quantity_received"`
	TotalCost         int64  `json:"total_cost"`
}

// PurchaseAnalyticsResponse represents purchase analytics summary and breakdowns.
type PurchaseAnalyticsResponse struct {
	Period              string                     `json:"period"`
	StartDate           string                     `json:"start_date"`
	EndDate             string                     `json:"end_date"`
	TotalTransactions   int64                      `json:"total_transactions"`
	TotalPurchase       int64                      `json:"total_purchase"`
	TotalItemsPurchased string                     `json:"total_items_purchased"`
	TotalGoodsReceived  string                     `json:"total_goods_received"`
	TotalPayments       int64                      `json:"total_payments"`
	OutstandingBalance  int64                      `json:"outstanding_balance"`
	BySupplier          []PurchaseBySupplierItem   `json:"by_supplier"`
	ByStore             []PurchaseByStoreItem      `json:"by_store"`
	TopProducts         []MostPurchasedProductItem `json:"top_products"`
}

// TopCustomerItem represents customer spending & frequency in the period.
type TopCustomerItem struct {
	CustomerID        string    `json:"customer_id"`
	CustomerName      string    `json:"customer_name"`
	Phone             string    `json:"phone"`
	TransactionCount  int64     `json:"transaction_count"`
	TotalNetSales     int64     `json:"total_net_sales"`
	LastTransactionAt time.Time `json:"last_transaction_at"`
}

// CustomerAnalyticsResponse represents customer metrics and top customers.
type CustomerAnalyticsResponse struct {
	Period                    string            `json:"period"`
	StartDate                 string            `json:"start_date"`
	EndDate                   string            `json:"end_date"`
	TotalCustomers            int64             `json:"total_customers"`
	ActiveCustomers           int64             `json:"active_customers"`
	NewCustomersInPeriod      int64             `json:"new_customers_in_period"`
	CustomersWithTransactions int64             `json:"customers_with_transactions"`
	TopCustomers              []TopCustomerItem `json:"top_customers"`
}

// StoreComparisonItem represents performance comparison for a single store.
type StoreComparisonItem struct {
	Rank               int    `json:"rank"`
	StoreID            string `json:"store_id"`
	StoreName          string `json:"store_name"`
	StoreCode          string `json:"store_code"`
	TransactionCount   int64  `json:"transaction_count"`
	NetSales           int64  `json:"net_sales"`
	AverageTransaction int64  `json:"average_transaction_value"`
	TotalProductsSold  string `json:"total_products_sold"`
	OtherIncome        int64  `json:"other_income"`
	Expenses           int64  `json:"expenses"`
	EstimatedNetProfit int64  `json:"estimated_net_profit"`
}

// StoreComparisonResponse represents store comparison report.
type StoreComparisonResponse struct {
	Period    string                `json:"period"`
	StartDate string                `json:"start_date"`
	EndDate   string                `json:"end_date"`
	Stores    []StoreComparisonItem `json:"stores"`
}

// CashierPerformanceItem represents sales & void metrics per cashier.
type CashierPerformanceItem struct {
	CashierID          string `json:"cashier_id"`
	CashierName        string `json:"cashier_name"`
	CompletedCount     int64  `json:"completed_count"`
	VoidedCount        int64  `json:"voided_count"`
	TotalNetSales      int64  `json:"total_net_sales"`
	AverageTransaction int64  `json:"average_transaction_value"`
}

// CashierPerformanceResponse represents cashier performance report.
type CashierPerformanceResponse struct {
	Period    string                   `json:"period"`
	StartDate string                   `json:"start_date"`
	EndDate   string                   `json:"end_date"`
	Cashiers  []CashierPerformanceItem `json:"cashiers"`
}
