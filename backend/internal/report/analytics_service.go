package report

import (
	"bytes"
	"context"
	"encoding/csv"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/shopspring/decimal"

	"business-management-saas/backend/internal/authorization"
	"business-management-saas/backend/pkg/database/db"
	apperrors "business-management-saas/backend/pkg/errors"
)

const inventoryValuationNote = "Valuasi persediaan berbasis metode costing (FIFO/Average) belum tersedia pada MVP. Nilai stok tidak dihitung dari harga jual agar tidak menyesatkan sebagai HPP."

func (s *service) GetProductPerformance(ctx context.Context, businessID, storeID, period, startDate, endDate string) (*ProductPerformanceResponse, error) {
	storeNull, err := s.resolveStoreFilter(ctx, businessID, storeID)
	if err != nil {
		return nil, err
	}
	dr, _, err := s.resolveBusinessRange(ctx, businessID, period, startDate, endDate)
	if err != nil {
		return nil, err
	}

	rows, err := s.queries.GetProductPerformanceList(ctx, db.GetProductPerformanceListParams{
		BusinessID:  businessID,
		CreatedAt:   dr.StartUTC,
		CreatedAt_2: dr.EndUTC,
		StoreID:     storeNull,
	})
	if err != nil {
		return nil, apperrors.InternalError(err)
	}

	all := make([]ProductPerformanceItem, 0, len(rows))
	for _, r := range rows {
		all = append(all, ProductPerformanceItem{
			ProductID:        r.ProductID,
			ProductName:      toStr(r.ProductName),
			SKU:              toStr(r.Sku),
			CategoryName:     toStr(r.CategoryName),
			QuantitySold:     toDecimalString(r.QuantitySold),
			TotalSales:       toInt64(r.TotalSales),
			TransactionCount: r.TransactionCount,
		})
	}

	topLimit := 10
	if len(all) < topLimit {
		topLimit = len(all)
	}
	best := all[:topLimit]

	least := make([]ProductPerformanceItem, 0, topLimit)
	for i := len(all) - 1; i >= 0 && len(least) < 10; i-- {
		least = append(least, all[i])
	}

	catRows, err := s.queries.GetSalesByCategory(ctx, db.GetSalesByCategoryParams{
		BusinessID:  businessID,
		CreatedAt:   dr.StartUTC,
		CreatedAt_2: dr.EndUTC,
		StoreID:     storeNull,
	})
	if err != nil {
		return nil, apperrors.InternalError(err)
	}
	var catTotal int64
	for _, c := range catRows {
		catTotal += toInt64(c.TotalSales)
	}
	byCat := make([]CategorySalesItem, 0, len(catRows))
	for _, c := range catRows {
		amt := toInt64(c.TotalSales)
		byCat = append(byCat, CategorySalesItem{
			CategoryID:       c.CategoryID,
			CategoryName:     c.CategoryName,
			QuantitySold:     toDecimalString(c.QuantitySold),
			TotalSales:       amt,
			TransactionCount: c.TransactionCount,
			Percentage:       computeSharePct(amt, catTotal),
		})
	}

	return &ProductPerformanceResponse{
		Period:       dr.Period,
		StartDate:    dr.StartDate.Format("2006-01-02"),
		EndDate:      dr.EndDate.Format("2006-01-02"),
		BestSelling:  best,
		LeastSelling: least,
		ByCategory:   byCat,
	}, nil
}

func (s *service) GetInventoryAnalytics(ctx context.Context, businessID, storeID string) (*InventoryAnalyticsResponse, error) {
	storeNull, err := s.resolveStoreFilter(ctx, businessID, storeID)
	if err != nil {
		return nil, err
	}

	rows, err := s.queries.GetCurrentStockAnalytics(ctx, db.GetCurrentStockAnalyticsParams{
		BusinessID: businessID,
		StoreID:    storeNull,
	})
	if err != nil {
		return nil, apperrors.InternalError(err)
	}

	var lowCount, outCount int64
	items := make([]InventoryStockItem, 0, len(rows))
	for _, r := range rows {
		qty, _ := decimal.NewFromString(r.Quantity)
		minQty, _ := decimal.NewFromString(r.MinimumStock)
		status := "IN_STOCK"
		if qty.Equal(decimal.Zero) {
			status = "OUT_OF_STOCK"
			outCount++
		} else if qty.LessThanOrEqual(minQty) {
			status = "LOW_STOCK"
			lowCount++
		}
		items = append(items, InventoryStockItem{
			ProductID:    r.ProductID,
			ProductName:  r.ProductName,
			SKU:          r.Sku,
			CategoryName: r.CategoryName,
			StoreID:      r.StoreID,
			StoreName:    r.StoreName,
			Unit:         r.Unit,
			Quantity:     r.Quantity,
			MinimumStock: r.MinimumStock,
			StockStatus:  status,
		})
	}

	return &InventoryAnalyticsResponse{
		TotalItems:         int64(len(items)),
		LowStockCount:      lowCount,
		OutOfStockCount:    outCount,
		Items:              items,
		ValuationSupported: false,
		ValuationNote:      inventoryValuationNote,
	}, nil
}

func (s *service) GetPurchaseAnalytics(ctx context.Context, businessID, storeID, period, startDate, endDate string) (*PurchaseAnalyticsResponse, error) {
	storeNull, err := s.resolveStoreFilter(ctx, businessID, storeID)
	if err != nil {
		return nil, err
	}
	dr, _, err := s.resolveBusinessRange(ctx, businessID, period, startDate, endDate)
	if err != nil {
		return nil, err
	}

	sumRow, err := s.queries.GetPurchaseAnalyticsSummary(ctx, db.GetPurchaseAnalyticsSummaryParams{
		BusinessID:     businessID,
		PurchaseDate:   dr.StartDate,
		PurchaseDate_2: dr.EndDate,
		StoreID:        storeNull,
	})
	if err != nil {
		return nil, apperrors.InternalError(err)
	}

	itemRow, err := s.queries.GetPurchaseItemsAnalyticsTotals(ctx, db.GetPurchaseItemsAnalyticsTotalsParams{
		BusinessID:     businessID,
		PurchaseDate:   dr.StartDate,
		PurchaseDate_2: dr.EndDate,
		StoreID:        storeNull,
	})
	if err != nil {
		return nil, apperrors.InternalError(err)
	}

	supRows, err := s.queries.GetPurchaseBySupplierAnalytics(ctx, db.GetPurchaseBySupplierAnalyticsParams{
		BusinessID:     businessID,
		PurchaseDate:   dr.StartDate,
		PurchaseDate_2: dr.EndDate,
		StoreID:        storeNull,
	})
	if err != nil {
		return nil, apperrors.InternalError(err)
	}
	bySup := make([]PurchaseBySupplierItem, 0, len(supRows))
	for _, r := range supRows {
		tot := toInt64(r.TotalPurchase)
		paid := toInt64(r.TotalPaid)
		bySup = append(bySup, PurchaseBySupplierItem{
			SupplierID:       r.SupplierID,
			SupplierName:     r.SupplierName,
			TransactionCount: r.TransactionCount,
			TotalPurchase:    tot,
			TotalPaid:        paid,
			Outstanding:      tot - paid,
		})
	}

	stRows, err := s.queries.GetPurchaseByStoreAnalytics(ctx, db.GetPurchaseByStoreAnalyticsParams{
		BusinessID:     businessID,
		PurchaseDate:   dr.StartDate,
		PurchaseDate_2: dr.EndDate,
	})
	if err != nil {
		return nil, apperrors.InternalError(err)
	}
	byStore := make([]PurchaseByStoreItem, 0, len(stRows))
	for _, r := range stRows {
		byStore = append(byStore, PurchaseByStoreItem{
			StoreID:          r.StoreID,
			StoreName:        r.StoreName,
			TransactionCount: r.TransactionCount,
			TotalPurchase:    toInt64(r.TotalPurchase),
			TotalPaid:        toInt64(r.TotalPaid),
		})
	}

	prodRows, err := s.queries.GetMostPurchasedProducts(ctx, db.GetMostPurchasedProductsParams{
		BusinessID:     businessID,
		PurchaseDate:   dr.StartDate,
		PurchaseDate_2: dr.EndDate,
		StoreID:        storeNull,
	})
	if err != nil {
		return nil, apperrors.InternalError(err)
	}
	topProd := make([]MostPurchasedProductItem, 0, len(prodRows))
	for _, r := range prodRows {
		topProd = append(topProd, MostPurchasedProductItem{
			ProductID:         r.ProductID,
			ProductName:       toStr(r.ProductName),
			SKU:               toStr(r.Sku),
			QuantityPurchased: toDecimalString(r.QuantityPurchased),
			QuantityReceived:  toDecimalString(r.QuantityReceived),
			TotalCost:         toInt64(r.TotalCost),
		})
	}

	return &PurchaseAnalyticsResponse{
		Period:              dr.Period,
		StartDate:           dr.StartDate.Format("2006-01-02"),
		EndDate:             dr.EndDate.Format("2006-01-02"),
		TotalTransactions:   sumRow.TotalTransactions,
		TotalPurchase:       toInt64(sumRow.TotalPurchase),
		TotalItemsPurchased: toDecimalString(itemRow.TotalItemsPurchased),
		TotalGoodsReceived:  toDecimalString(itemRow.TotalGoodsReceived),
		TotalPayments:       toInt64(sumRow.TotalPayments),
		OutstandingBalance:  toInt64(sumRow.OutstandingBalance),
		BySupplier:          bySup,
		ByStore:             byStore,
		TopProducts:         topProd,
	}, nil
}

func (s *service) GetCustomerAnalytics(ctx context.Context, businessID, storeID, period, startDate, endDate string) (*CustomerAnalyticsResponse, error) {
	storeNull, err := s.resolveStoreFilter(ctx, businessID, storeID)
	if err != nil {
		return nil, err
	}
	dr, _, err := s.resolveBusinessRange(ctx, businessID, period, startDate, endDate)
	if err != nil {
		return nil, err
	}

	sumRow, err := s.queries.GetCustomerAnalyticsSummary(ctx, db.GetCustomerAnalyticsSummaryParams{
		CreatedAt:   dr.StartUTC,
		CreatedAt_2: dr.EndUTC,
		BusinessID:  businessID,
	})
	if err != nil {
		return nil, apperrors.InternalError(err)
	}

	topRows, err := s.queries.GetTopCustomersAnalytics(ctx, db.GetTopCustomersAnalyticsParams{
		BusinessID:  businessID,
		CreatedAt:   dr.StartUTC,
		CreatedAt_2: dr.EndUTC,
		StoreID:     storeNull,
	})
	if err != nil {
		return nil, apperrors.InternalError(err)
	}

	top := make([]TopCustomerItem, 0, len(topRows))
	for _, r := range topRows {
		var lastTx time.Time
		if r.LastTransactionAt != nil {
			if t, ok := r.LastTransactionAt.(time.Time); ok {
				lastTx = t
			}
		}
		top = append(top, TopCustomerItem{
			CustomerID:        r.CustomerID,
			CustomerName:      r.CustomerName,
			Phone:             r.Phone,
			TransactionCount:  r.TransactionCount,
			TotalNetSales:     toInt64(r.TotalNetSales),
			LastTransactionAt: lastTx,
		})
	}

	return &CustomerAnalyticsResponse{
		Period:                    dr.Period,
		StartDate:                 dr.StartDate.Format("2006-01-02"),
		EndDate:                   dr.EndDate.Format("2006-01-02"),
		TotalCustomers:            sumRow.TotalCustomers,
		ActiveCustomers:           toInt64(sumRow.ActiveCustomers),
		NewCustomersInPeriod:      toInt64(sumRow.NewCustomers),
		CustomersWithTransactions: int64(len(top)),
		TopCustomers:              top,
	}, nil
}

func (s *service) GetStoreComparison(ctx context.Context, businessID, period, startDate, endDate string) (*StoreComparisonResponse, error) {
	if tc, ok := authorization.GetTenantContext(ctx); ok {
		if tc.RoleName != authorization.RoleOwner && tc.RoleName != authorization.RoleFinance {
			return nil, apperrors.New(403, "FORBIDDEN", "Store comparison is restricted to OWNER and FINANCE roles")
		}
	}
	dr, _, err := s.resolveBusinessRange(ctx, businessID, period, startDate, endDate)
	if err != nil {
		return nil, err
	}

	salesRows, err := s.queries.GetStoreSalesComparison(ctx, db.GetStoreSalesComparisonParams{
		CreatedAt:   dr.StartUTC,
		CreatedAt_2: dr.EndUTC,
		BusinessID:  businessID,
	})
	if err != nil {
		return nil, apperrors.InternalError(err)
	}

	qtyRows, err := s.queries.GetStoreItemsSoldComparison(ctx, db.GetStoreItemsSoldComparisonParams{
		BusinessID:  businessID,
		CreatedAt:   dr.StartUTC,
		CreatedAt_2: dr.EndUTC,
	})
	if err != nil {
		return nil, apperrors.InternalError(err)
	}
	qtyByStore := make(map[string]string, len(qtyRows))
	for _, q := range qtyRows {
		qtyByStore[q.StoreID] = toDecimalString(q.TotalProductsSold)
	}

	incRows, err := s.queries.GetStoreIncomeComparison(ctx, db.GetStoreIncomeComparisonParams{
		BusinessID:   businessID,
		IncomeDate:   dr.StartDate,
		IncomeDate_2: dr.EndDate,
	})
	if err != nil {
		return nil, apperrors.InternalError(err)
	}
	incByStore := make(map[string]int64, len(incRows))
	for _, r := range incRows {
		if r.StoreID.Valid {
			incByStore[r.StoreID.String] = toInt64(r.OtherIncome)
		}
	}

	expRows, err := s.queries.GetStoreExpenseComparison(ctx, db.GetStoreExpenseComparisonParams{
		BusinessID:    businessID,
		ExpenseDate:   dr.StartDate,
		ExpenseDate_2: dr.EndDate,
	})
	if err != nil {
		return nil, apperrors.InternalError(err)
	}
	expByStore := make(map[string]int64, len(expRows))
	for _, r := range expRows {
		if r.StoreID.Valid {
			expByStore[r.StoreID.String] = toInt64(r.TotalExpenses)
		}
	}

	stores := make([]StoreComparisonItem, 0, len(salesRows))
	for idx, r := range salesRows {
		net := toInt64(r.NetSales)
		var avg int64
		if r.TransactionCount > 0 {
			avg = net / r.TransactionCount
		}
		inc := incByStore[r.StoreID]
		exp := expByStore[r.StoreID]
		qtySold := qtyByStore[r.StoreID]
		if qtySold == "" {
			qtySold = "0.000"
		}
		stores = append(stores, StoreComparisonItem{
			Rank:               idx + 1,
			StoreID:            r.StoreID,
			StoreName:          r.StoreName,
			StoreCode:          r.StoreCode,
			TransactionCount:   r.TransactionCount,
			NetSales:           net,
			AverageTransaction: avg,
			TotalProductsSold:  qtySold,
			OtherIncome:        inc,
			Expenses:           exp,
			EstimatedNetProfit: (net + inc) - exp,
		})
	}

	return &StoreComparisonResponse{
		Period:    dr.Period,
		StartDate: dr.StartDate.Format("2006-01-02"),
		EndDate:   dr.EndDate.Format("2006-01-02"),
		Stores:    stores,
	}, nil
}

func (s *service) GetCashierPerformance(ctx context.Context, businessID, storeID, period, startDate, endDate string) (*CashierPerformanceResponse, error) {
	storeNull, err := s.resolveStoreFilter(ctx, businessID, storeID)
	if err != nil {
		return nil, err
	}
	dr, _, err := s.resolveBusinessRange(ctx, businessID, period, startDate, endDate)
	if err != nil {
		return nil, err
	}

	rows, err := s.queries.GetCashierPerformance(ctx, db.GetCashierPerformanceParams{
		BusinessID:  businessID,
		CreatedAt:   dr.StartUTC,
		CreatedAt_2: dr.EndUTC,
		StoreID:     storeNull,
	})
	if err != nil {
		return nil, apperrors.InternalError(err)
	}

	cashiers := make([]CashierPerformanceItem, 0, len(rows))
	for _, r := range rows {
		net := toInt64(r.TotalNetSales)
		var avg int64
		if r.CompletedCount > 0 {
			avg = net / r.CompletedCount
		}
		cashiers = append(cashiers, CashierPerformanceItem{
			CashierID:          r.CashierID,
			CashierName:        r.CashierName,
			CompletedCount:     r.CompletedCount,
			VoidedCount:        r.VoidedCount,
			TotalNetSales:      net,
			AverageTransaction: avg,
		})
	}

	return &CashierPerformanceResponse{
		Period:    dr.Period,
		StartDate: dr.StartDate.Format("2006-01-02"),
		EndDate:   dr.EndDate.Format("2006-01-02"),
		Cashiers:  cashiers,
	}, nil
}

// SanitizeCSVCell prevents CSV formula injection for text values starting with =, +, -, @, tab, or CR.
func SanitizeCSVCell(val string) string {
	if val == "" {
		return ""
	}
	first := val[0]
	if first == '=' || first == '+' || first == '-' || first == '@' || first == '\t' || first == '\r' {
		return "'" + val
	}
	return val
}

func (s *service) ExportCSV(ctx context.Context, businessID, reportType, storeID, period, startDate, endDate string) (string, []byte, error) {
	var buf bytes.Buffer
	// Write UTF-8 BOM for Excel compatibility
	buf.Write([]byte{0xEF, 0xBB, 0xBF})
	w := csv.NewWriter(&buf)

	writeRow := func(cols ...string) error {
		safe := make([]string, len(cols))
		for i, c := range cols {
			safe[i] = SanitizeCSVCell(c)
		}
		return w.Write(safe)
	}

	rt := strings.ToLower(strings.TrimSpace(reportType))
	switch rt {
	case "sales":
		rep, err := s.GetSalesReport(ctx, businessID, storeID, period, startDate, endDate, "")
		if err != nil {
			return "", nil, err
		}
		_ = writeRow("Ringkasan", "Periode", rep.StartDate+" s/d "+rep.EndDate, "", "")
		_ = writeRow("Ringkasan", "Gross Subtotal (Rp)", strconv.FormatInt(rep.GrossSubtotal, 10), "Total Diskon (Rp)", strconv.FormatInt(rep.TotalDiscount, 10))
		_ = writeRow("Ringkasan", "Net Sales (Rp)", strconv.FormatInt(rep.NetSales, 10), "Total Pajak (Rp)", strconv.FormatInt(rep.TotalTax, 10))
		_ = writeRow("Ringkasan", "Grand Total (Rp)", strconv.FormatInt(rep.GrandTotal, 10), "Transaksi Selesai", strconv.FormatInt(rep.CompletedCount, 10))
		_ = writeRow("", "", "", "", "")
		_ = writeRow("Tanggal", "Net Sales (Rp)", "Grand Total (Rp)", "", "")
		for _, pt := range rep.SalesByDay {
			_ = writeRow(pt.Date, strconv.FormatInt(pt.NetSales, 10), strconv.FormatInt(pt.GrandTotal, 10), "", "")
		}
		_ = writeRow("", "", "", "", "")
		_ = writeRow("Metode Pembayaran", "Jumlah Payment", "Total Nominal (Rp)", "", "")
		for _, pm := range rep.SalesByPaymentMethod {
			_ = writeRow(pm.Name, strconv.FormatInt(pm.PaymentCount, 10), strconv.FormatInt(pm.TotalAmount, 10), "", "")
		}
	case "cash_flow":
		rep, err := s.GetCashFlowReport(ctx, businessID, storeID, period, startDate, endDate)
		if err != nil {
			return "", nil, err
		}
		_ = writeRow("Kategori", "Komponen", "Nominal (Rp)")
		_ = writeRow("Periode", rep.StartDate+" s/d "+rep.EndDate, "")
		_ = writeRow("Kas Masuk", "Penjualan Tunai", strconv.FormatInt(rep.SalesCashInflow, 10))
		_ = writeRow("Kas Masuk", "Penjualan Non-Tunai", strconv.FormatInt(rep.SalesNonCash, 10))
		_ = writeRow("Kas Masuk", "Pemasukan Lain", strconv.FormatInt(rep.OtherIncomeInflow, 10))
		_ = writeRow("Kas Masuk", "Total Kas Masuk", strconv.FormatInt(rep.TotalInflow, 10))
		_ = writeRow("Kas Keluar", "Pengeluaran Operasional", strconv.FormatInt(rep.ExpenseOutflow, 10))
		_ = writeRow("Kas Keluar", "Pembayaran Pembelian Supplier", strconv.FormatInt(rep.PurchaseOutflow, 10))
		_ = writeRow("Kas Keluar", "Total Kas Keluar", strconv.FormatInt(rep.TotalOutflow, 10))
		_ = writeRow("Ringkasan", "Arus Kas Bersih (Net Cash Flow)", strconv.FormatInt(rep.NetCashFlow, 10))
		_ = writeRow("Ringkasan", "Total Saldo Akun Kas & Bank", strconv.FormatInt(rep.TotalAccountSaldo, 10))
		_ = writeRow("", "", "")
		_ = writeRow("Tanggal", "Kas Masuk (Rp)", "Kas Keluar (Rp)")
		for _, pt := range rep.DailySeries {
			_ = writeRow(pt.Date, strconv.FormatInt(pt.Inflow, 10), strconv.FormatInt(pt.Outflow, 10))
		}
	case "products":
		rep, err := s.GetProductPerformance(ctx, businessID, storeID, period, startDate, endDate)
		if err != nil {
			return "", nil, err
		}
		_ = writeRow("Produk", "SKU", "Kategori", "Qty Terjual", "Total Penjualan (Rp)", "Jumlah Transaksi")
		for _, p := range rep.BestSelling {
			_ = writeRow(p.ProductName, p.SKU, p.CategoryName, p.QuantitySold, strconv.FormatInt(p.TotalSales, 10), strconv.FormatInt(p.TransactionCount, 10))
		}
	case "inventory":
		rep, err := s.GetInventoryAnalytics(ctx, businessID, storeID)
		if err != nil {
			return "", nil, err
		}
		_ = writeRow("Produk", "SKU", "Kategori", "Toko", "Stok Saat Ini", "Stok Minimum", "Satuan", "Status")
		for _, it := range rep.Items {
			_ = writeRow(it.ProductName, it.SKU, it.CategoryName, it.StoreName, it.Quantity, it.MinimumStock, it.Unit, it.StockStatus)
		}
	case "purchases":
		rep, err := s.GetPurchaseAnalytics(ctx, businessID, storeID, period, startDate, endDate)
		if err != nil {
			return "", nil, err
		}
		_ = writeRow("Supplier", "Jumlah Transaksi", "Total Pembelian (Rp)", "Total Terbayar (Rp)", "Sisa Tagihan (Rp)")
		for _, sp := range rep.BySupplier {
			_ = writeRow(sp.SupplierName, strconv.FormatInt(sp.TransactionCount, 10), strconv.FormatInt(sp.TotalPurchase, 10), strconv.FormatInt(sp.TotalPaid, 10), strconv.FormatInt(sp.Outstanding, 10))
		}
	case "financial":
		rep, err := s.GetProfitLossReport(ctx, businessID, storeID, period, startDate, endDate)
		if err != nil {
			return "", nil, err
		}
		_ = writeRow("Bagian", "Komponen / Kategori", "Jumlah Transaksi", "Nominal (Rp)")
		_ = writeRow("Periode", rep.StartDate+" s/d "+rep.EndDate, "", "")
		_ = writeRow("Pendapatan", "Penjualan Bersih (Net Sales)", "", strconv.FormatInt(rep.Revenue.NetSales, 10))
		_ = writeRow("Pendapatan", "Pemasukan Lain (Other Income)", "", strconv.FormatInt(rep.Revenue.OtherIncome, 10))
		_ = writeRow("Pendapatan", "Total Pendapatan", "", strconv.FormatInt(rep.Revenue.TotalRevenue, 10))
		_ = writeRow("HPP", "Estimasi HPP / Modal Terjual (COGS)", "", strconv.FormatInt(rep.EstimatedCOGS, 10))
		_ = writeRow("HPP", "Laba Kotor (Gross Profit)", "", strconv.FormatInt(rep.GrossProfit, 10))
		_ = writeRow("HPP", "Gross Margin (%)", "", fmt.Sprintf("%.2f%%", rep.GrossMarginPct))
		for _, cat := range rep.Expenses.ByCategory {
			_ = writeRow("Pengeluaran", cat.CategoryName, strconv.FormatInt(cat.EntryCount, 10), strconv.FormatInt(cat.TotalAmount, 10))
		}
		_ = writeRow("Pengeluaran", "Total Pengeluaran", "", strconv.FormatInt(rep.Expenses.TotalExpenses, 10))
		marginPct := 0.0
		if rep.Revenue.TotalRevenue > 0 {
			marginPct = float64(rep.EstimatedNetProfit) * 100.0 / float64(rep.Revenue.TotalRevenue)
		}
		_ = writeRow("Ringkasan", "Estimasi Laba Bersih", "", strconv.FormatInt(rep.EstimatedNetProfit, 10))
		_ = writeRow("Ringkasan", "Margin Laba Bersih (%)", "", fmt.Sprintf("%.2f%%", marginPct))
		_ = writeRow("Ringkasan", "Pajak Penjualan Terkumpul", "", strconv.FormatInt(rep.TotalTaxCollected, 10))
	case "incomes":
		rep, err := s.GetIncomeReport(ctx, businessID, storeID, period, startDate, endDate, "")
		if err != nil {
			return "", nil, err
		}
		_ = writeRow("Kategori Pemasukan", "Jumlah Transaksi", "Total Nominal (Rp)")
		for _, c := range rep.ByCategory {
			_ = writeRow(c.CategoryName, strconv.FormatInt(c.EntryCount, 10), strconv.FormatInt(c.TotalAmount, 10))
		}
		_ = writeRow("TOTAL PEMASUKAN LAIN", strconv.FormatInt(rep.TotalCount, 10), strconv.FormatInt(rep.TotalAmount, 10))
	case "expenses":
		rep, err := s.GetExpenseReport(ctx, businessID, storeID, period, startDate, endDate, "")
		if err != nil {
			return "", nil, err
		}
		_ = writeRow("Kategori Pengeluaran", "Jumlah Transaksi", "Total Nominal (Rp)")
		for _, c := range rep.ByCategory {
			_ = writeRow(c.CategoryName, strconv.FormatInt(c.EntryCount, 10), strconv.FormatInt(c.TotalAmount, 10))
		}
		_ = writeRow("TOTAL PENGELUARAN", strconv.FormatInt(rep.TotalCount, 10), strconv.FormatInt(rep.TotalAmount, 10))
	case "customers":
		rep, err := s.GetCustomerAnalytics(ctx, businessID, storeID, period, startDate, endDate)
		if err != nil {
			return "", nil, err
		}
		_ = writeRow("Pelanggan", "Telepon", "Jumlah Transaksi", "Total Net Sales (Rp)")
		for _, c := range rep.TopCustomers {
			_ = writeRow(c.CustomerName, c.Phone, strconv.FormatInt(c.TransactionCount, 10), strconv.FormatInt(c.TotalNetSales, 10))
		}
	case "stores":
		rep, err := s.GetStoreComparison(ctx, businessID, period, startDate, endDate)
		if err != nil {
			return "", nil, err
		}
		_ = writeRow("Peringkat", "Kode", "Toko", "Transaksi", "Net Sales (Rp)", "Rata-rata (Rp)", "Produk Terjual", "Pemasukan Lain (Rp)", "Pengeluaran (Rp)", "Estimasi Laba (Rp)")
		for _, st := range rep.Stores {
			_ = writeRow(
				strconv.Itoa(st.Rank), st.StoreCode, st.StoreName,
				strconv.FormatInt(st.TransactionCount, 10), strconv.FormatInt(st.NetSales, 10),
				strconv.FormatInt(st.AverageTransaction, 10), st.TotalProductsSold,
				strconv.FormatInt(st.OtherIncome, 10), strconv.FormatInt(st.Expenses, 10),
				strconv.FormatInt(st.EstimatedNetProfit, 10),
			)
		}
	case "cashiers":
		rep, err := s.GetCashierPerformance(ctx, businessID, storeID, period, startDate, endDate)
		if err != nil {
			return "", nil, err
		}
		_ = writeRow("Kasir", "Transaksi Aktif", "Transaksi Void", "Total Net Sales (Rp)", "Rata-rata (Rp)")
		for _, c := range rep.Cashiers {
			_ = writeRow(c.CashierName, strconv.FormatInt(c.CompletedCount, 10), strconv.FormatInt(c.VoidedCount, 10), strconv.FormatInt(c.TotalNetSales, 10), strconv.FormatInt(c.AverageTransaction, 10))
		}
	default:
		return "", nil, apperrors.ValidationError("Unsupported export report type: " + reportType)
	}

	w.Flush()
	if err := w.Error(); err != nil {
		return "", nil, apperrors.InternalError(err)
	}
	filename := fmt.Sprintf("report-%s-%s.csv", rt, time.Now().UTC().Format("20060102"))
	return filename, buf.Bytes(), nil
}

func toStr(v interface{}) string {
	if v == nil {
		return ""
	}
	switch val := v.(type) {
	case string:
		return val
	case []byte:
		return string(val)
	default:
		return fmt.Sprintf("%v", val)
	}
}
