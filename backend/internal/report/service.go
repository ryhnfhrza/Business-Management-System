package report

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/shopspring/decimal"

	"business-management-saas/backend/internal/authorization"
	"business-management-saas/backend/pkg/database/db"
	apperrors "business-management-saas/backend/pkg/errors"
)

const profitDisclaimer = "Laba bersih merupakan estimasi sederhana (Total Pendapatan dikurangi Total Pengeluaran) dan belum memperhitungkan HPP/COGS secara akuntansi."

// Service defines financial summary, dashboard, and reporting operations.
type Service interface {
	GetFinancialSummary(ctx context.Context, businessID, storeID, period, startDate, endDate string) (*FinancialSummaryResponse, error)
	GetDashboardSummary(ctx context.Context, businessID, storeID, period, startDate, endDate string) (*DashboardSummaryResponse, error)
	GetSalesReport(ctx context.Context, businessID, storeID, period, startDate, endDate, cashierID string) (*SalesReportResponse, error)
	GetIncomeReport(ctx context.Context, businessID, storeID, period, startDate, endDate, categoryID string) (*IncomeReportResponse, error)
	GetExpenseReport(ctx context.Context, businessID, storeID, period, startDate, endDate, categoryID string) (*ExpenseReportResponse, error)
	GetProfitLossReport(ctx context.Context, businessID, storeID, period, startDate, endDate string) (*ProfitLossReportResponse, error)
	GetProductPerformance(ctx context.Context, businessID, storeID, period, startDate, endDate string) (*ProductPerformanceResponse, error)
	GetInventoryAnalytics(ctx context.Context, businessID, storeID string) (*InventoryAnalyticsResponse, error)
	GetPurchaseAnalytics(ctx context.Context, businessID, storeID, period, startDate, endDate string) (*PurchaseAnalyticsResponse, error)
	GetCustomerAnalytics(ctx context.Context, businessID, storeID, period, startDate, endDate string) (*CustomerAnalyticsResponse, error)
	GetStoreComparison(ctx context.Context, businessID, period, startDate, endDate string) (*StoreComparisonResponse, error)
	GetCashierPerformance(ctx context.Context, businessID, storeID, period, startDate, endDate string) (*CashierPerformanceResponse, error)
	GetCashFlowReport(ctx context.Context, businessID, storeID, period, startDate, endDate string) (*CashFlowReportResponse, error)
	ExportCSV(ctx context.Context, businessID, reportType, storeID, period, startDate, endDate string) (string, []byte, error)
}

type service struct {
	sqlDB   *sql.DB
	queries *db.Queries
}

// NewService creates a new report Service.
func NewService(sqlDB *sql.DB) Service {
	return &service{sqlDB: sqlDB, queries: db.New(sqlDB)}
}

func (s *service) resolveStoreFilter(ctx context.Context, businessID, requestedStoreID string) (sql.NullString, error) {
	req := strings.TrimSpace(requestedStoreID)
	if strings.EqualFold(req, "ALL") {
		req = ""
	}
	if s.sqlDB != nil {
		if tc, ok := authorization.GetTenantContext(ctx); ok {
			ac, _ := authorization.GetAuthContext(ctx)
			return authorization.ResolveOptionalStoreFilter(ctx, s.sqlDB, businessID, ac.UserID, tc.RoleName, req)
		}
	}
	if req == "" {
		return sql.NullString{}, nil
	}
	return sql.NullString{String: req, Valid: true}, nil
}

func (s *service) resolveBusinessRange(ctx context.Context, businessID, period, startDate, endDate string) (DateRange, *time.Location, error) {
	biz, err := s.queries.GetBusinessByID(ctx, businessID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return DateRange{}, nil, apperrors.NotFound("Business not found")
		}
		return DateRange{}, nil, apperrors.InternalError(err)
	}

	dr, err := ResolvePeriod(period, startDate, endDate, biz.Timezone, time.Now().UTC())
	if err != nil {
		return DateRange{}, nil, apperrors.ValidationError(err.Error())
	}

	loc, err := time.LoadLocation(biz.Timezone)
	if err != nil {
		loc = time.FixedZone("Asia/Jakarta", 7*3600)
	}
	return dr, loc, nil
}

func (s *service) buildSummary(ctx context.Context, businessID string, storeNull sql.NullString, dr DateRange, includeComparison bool) (*FinancialSummaryResponse, error) {
	salesAgg, err := s.queries.GetSalesAggregation(ctx, db.GetSalesAggregationParams{
		BusinessID:  businessID,
		CreatedAt:   dr.StartUTC,
		CreatedAt_2: dr.EndUTC,
		StoreID:     storeNull,
	})
	if err != nil {
		return nil, apperrors.InternalError(err)
	}

	incomeAgg, err := s.queries.GetOtherIncomeTotal(ctx, db.GetOtherIncomeTotalParams{
		BusinessID:   businessID,
		IncomeDate:   dr.StartDate,
		IncomeDate_2: dr.EndDate,
		StoreID:      storeNull,
	})
	if err != nil {
		return nil, apperrors.InternalError(err)
	}

	expenseAgg, err := s.queries.GetExpensesTotal(ctx, db.GetExpensesTotalParams{
		BusinessID:    businessID,
		ExpenseDate:   dr.StartDate,
		ExpenseDate_2: dr.EndDate,
		StoreID:       storeNull,
	})
	if err != nil {
		return nil, apperrors.InternalError(err)
	}

	netSales := toInt64(salesAgg.NetSales)
	otherIncome := toInt64(incomeAgg.TotalAmount)
	totalRevenue := netSales + otherIncome
	totalExpenses := toInt64(expenseAgg.TotalAmount)
	estimatedProfit := totalRevenue - totalExpenses
	totalTax := toInt64(salesAgg.TotalTax)

	res := &FinancialSummaryResponse{
		Period:              dr.Period,
		StartDate:           dr.StartDate.Format("2006-01-02"),
		EndDate:             dr.EndDate.Format("2006-01-02"),
		NetSales:            netSales,
		OtherIncome:         otherIncome,
		TotalRevenue:        totalRevenue,
		TotalExpenses:       totalExpenses,
		EstimatedNetProfit:  estimatedProfit,
		TotalTax:            totalTax,
		CompletedSalesCount: toInt64(salesAgg.CompletedCount),
		VoidedSalesCount:    toInt64(salesAgg.VoidedCount),
		IncomeCount:         incomeAgg.TotalCount,
		ExpenseCount:        expenseAgg.TotalCount,
		Disclaimer:          profitDisclaimer,
	}

	if includeComparison {
		prevSalesAgg, err := s.queries.GetSalesAggregation(ctx, db.GetSalesAggregationParams{
			BusinessID:  businessID,
			CreatedAt:   dr.PrevStartUTC,
			CreatedAt_2: dr.PrevEndUTC,
			StoreID:     storeNull,
		})
		if err != nil {
			return nil, apperrors.InternalError(err)
		}
		prevIncomeAgg, err := s.queries.GetOtherIncomeTotal(ctx, db.GetOtherIncomeTotalParams{
			BusinessID:   businessID,
			IncomeDate:   dr.PrevStartDate,
			IncomeDate_2: dr.PrevEndDate,
			StoreID:      storeNull,
		})
		if err != nil {
			return nil, apperrors.InternalError(err)
		}
		prevExpenseAgg, err := s.queries.GetExpensesTotal(ctx, db.GetExpensesTotalParams{
			BusinessID:    businessID,
			ExpenseDate:   dr.PrevStartDate,
			ExpenseDate_2: dr.PrevEndDate,
			StoreID:       storeNull,
		})
		if err != nil {
			return nil, apperrors.InternalError(err)
		}

		prevNetSales := toInt64(prevSalesAgg.NetSales)
		prevTotalRev := prevNetSales + toInt64(prevIncomeAgg.TotalAmount)
		prevTotalExp := toInt64(prevExpenseAgg.TotalAmount)
		prevProfit := prevTotalRev - prevTotalExp

		res.Comparison = &PeriodComparison{
			PreviousNetSales:           prevNetSales,
			PreviousTotalRevenue:       prevTotalRev,
			PreviousTotalExpenses:      prevTotalExp,
			PreviousEstimatedNetProfit: prevProfit,
			NetSalesChangePct:          ComputePercentageChange(netSales, prevNetSales),
			TotalRevenueChangePct:      ComputePercentageChange(totalRevenue, prevTotalRev),
			TotalExpensesChangePct:     ComputePercentageChange(totalExpenses, prevTotalExp),
			NetProfitChangePct:         ComputePercentageChange(estimatedProfit, prevProfit),
		}
	}

	return res, nil
}

func (s *service) GetFinancialSummary(ctx context.Context, businessID, storeID, period, startDate, endDate string) (*FinancialSummaryResponse, error) {
	storeNull, err := s.resolveStoreFilter(ctx, businessID, storeID)
	if err != nil {
		return nil, err
	}
	dr, _, err := s.resolveBusinessRange(ctx, businessID, period, startDate, endDate)
	if err != nil {
		return nil, err
	}
	return s.buildSummary(ctx, businessID, storeNull, dr, true)
}

func (s *service) GetDashboardSummary(ctx context.Context, businessID, storeID, period, startDate, endDate string) (*DashboardSummaryResponse, error) {
	if period == "" {
		period = "this_month"
	}
	storeNull, err := s.resolveStoreFilter(ctx, businessID, storeID)
	if err != nil {
		return nil, err
	}
	dr, loc, err := s.resolveBusinessRange(ctx, businessID, period, startDate, endDate)
	if err != nil {
		return nil, err
	}

	summary, err := s.buildSummary(ctx, businessID, storeNull, dr, true)
	if err != nil {
		return nil, err
	}

	salesTrendRows, err := s.queries.GetSalesForTrend(ctx, db.GetSalesForTrendParams{
		BusinessID:  businessID,
		CreatedAt:   dr.StartUTC,
		CreatedAt_2: dr.EndUTC,
		StoreID:     storeNull,
	})
	if err != nil {
		return nil, apperrors.InternalError(err)
	}

	incomeRows, err := s.queries.ListIncomes(ctx, db.ListIncomesParams{
		BusinessID: businessID,
		StoreID:    storeNull,
		Status:     sql.NullString{String: "ACTIVE", Valid: true},
		StartDate:  sql.NullTime{Time: dr.StartDate, Valid: true},
		EndDate:    sql.NullTime{Time: dr.EndDate, Valid: true},
		Search:     sql.NullString{},
		Limit:      1000,
		Offset:     0,
	})
	if err != nil {
		return nil, apperrors.InternalError(err)
	}

	expenseRows, err := s.queries.ListExpenses(ctx, db.ListExpensesParams{
		BusinessID: businessID,
		StoreID:    storeNull,
		Status:     sql.NullString{String: "ACTIVE", Valid: true},
		StartDate:  sql.NullTime{Time: dr.StartDate, Valid: true},
		EndDate:    sql.NullTime{Time: dr.EndDate, Valid: true},
		Search:     sql.NullString{},
		Limit:      1000,
		Offset:     0,
	})
	if err != nil {
		return nil, apperrors.InternalError(err)
	}

	trend := buildDailyTrend(dr, loc, salesTrendRows, incomeRows, expenseRows)

	expenseBreakdownRows, err := s.queries.GetExpenseBreakdownByCategory(ctx, db.GetExpenseBreakdownByCategoryParams{
		BusinessID:    businessID,
		ExpenseDate:   dr.StartDate,
		ExpenseDate_2: dr.EndDate,
		StoreID:       storeNull,
	})
	if err != nil {
		return nil, apperrors.InternalError(err)
	}
	expenseBreakdown := buildCategoryBreakdownFromExpenses(expenseBreakdownRows, summary.TotalExpenses)

	pmRows, err := s.queries.GetSalesByPaymentMethod(ctx, db.GetSalesByPaymentMethodParams{
		BusinessID:  businessID,
		CreatedAt:   dr.StartUTC,
		CreatedAt_2: dr.EndUTC,
		StoreID:     storeNull,
	})
	if err != nil {
		return nil, apperrors.InternalError(err)
	}
	pmDist := buildPaymentDistribution(pmRows)

	topRows, err := s.queries.GetTopSellingProducts(ctx, db.GetTopSellingProductsParams{
		BusinessID:  businessID,
		CreatedAt:   dr.StartUTC,
		CreatedAt_2: dr.EndUTC,
		StoreID:     storeNull,
		Limit:       5,
	})
	if err != nil {
		return nil, apperrors.InternalError(err)
	}
	topProducts := make([]TopProductItem, 0, len(topRows))
	for _, r := range topRows {
		topProducts = append(topProducts, TopProductItem{
			ProductID:    r.ProductID,
			ProductName:  r.ProductName,
			SKU:          r.Sku.String,
			QuantitySold: toDecimalString(r.QuantitySold),
			TotalSales:   toInt64(r.TotalSales),
		})
	}

	invSummary, err := s.queries.GetInventorySummary(ctx, db.GetInventorySummaryParams{
		StoreID:    storeNull,
		BusinessID: businessID,
	})
	if err != nil {
		return nil, apperrors.InternalError(err)
	}
	lowStockRows, err := s.queries.ListInventories(ctx, db.ListInventoriesParams{
		StoreID:      storeNull,
		BusinessID:   businessID,
		Search:       sql.NullString{},
		LowStockOnly: true,
		Limit:        5,
		Offset:       0,
	})
	if err != nil {
		return nil, apperrors.InternalError(err)
	}
	lowItems := make([]LowStockItem, 0, len(lowStockRows))
	for _, r := range lowStockRows {
		lowItems = append(lowItems, LowStockItem{
			ProductID:    r.ProductID,
			ProductName:  r.ProductName,
			SKU:          r.Sku.String,
			Unit:         r.Unit,
			Quantity:     r.Quantity,
			MinimumStock: r.MinimumStock,
		})
	}

	recentSaleRows, err := s.queries.ListSalesByBusiness(ctx, db.ListSalesByBusinessParams{
		BusinessID: businessID,
		StoreID:    storeNull,
		Search:     sql.NullString{},
		SortDir:    "DESC",
		Limit:      5,
		Offset:     0,
	})
	if err != nil {
		return nil, apperrors.InternalError(err)
	}
	recentSales := make([]RecentSaleItem, 0, len(recentSaleRows))
	for _, r := range recentSaleRows {
		recentSales = append(recentSales, RecentSaleItem{
			ID:                r.ID,
			TransactionNumber: r.TransactionNumber,
			CashierName:       r.CashierName,
			GrandTotal:        r.GrandTotal,
			Status:            string(r.Status),
			CreatedAt:         r.CreatedAt,
		})
	}

	recentIncomeRows, err := s.queries.ListIncomes(ctx, db.ListIncomesParams{
		BusinessID: businessID,
		StoreID:    storeNull,
		Search:     sql.NullString{},
		Limit:      5,
		Offset:     0,
	})
	if err != nil {
		return nil, apperrors.InternalError(err)
	}
	recentIncomes := make([]RecentFinanceItem, 0, len(recentIncomeRows))
	for _, r := range recentIncomeRows {
		recentIncomes = append(recentIncomes, RecentFinanceItem{
			ID:             r.ID,
			DocumentNumber: r.IncomeNumber,
			CategoryName:   r.CategoryName.String,
			Description:    r.Description.String,
			Amount:         r.Amount,
			EntryDate:      r.IncomeDate,
			Status:         r.Status,
		})
	}

	recentExpenseRows, err := s.queries.ListExpenses(ctx, db.ListExpensesParams{
		BusinessID: businessID,
		StoreID:    storeNull,
		Search:     sql.NullString{},
		Limit:      5,
		Offset:     0,
	})
	if err != nil {
		return nil, apperrors.InternalError(err)
	}
	recentExpenses := make([]RecentFinanceItem, 0, len(recentExpenseRows))
	for _, r := range recentExpenseRows {
		recentExpenses = append(recentExpenses, RecentFinanceItem{
			ID:             r.ID,
			DocumentNumber: r.ExpenseNumber,
			CategoryName:   r.CategoryName,
			Description:    r.Description.String,
			Amount:         r.Amount,
			EntryDate:      r.ExpenseDate,
			Status:         r.Status,
		})
	}

	return &DashboardSummaryResponse{
		Summary:                   *summary,
		SalesTrend:                trend,
		ExpenseByCategory:         expenseBreakdown,
		PaymentMethodDistribution: pmDist,
		TopSellingProducts:        topProducts,
		LowStockSummary: LowStockSummary{
			TotalProducts:   invSummary.TotalProducts,
			LowStockCount:   toInt64(invSummary.LowStockCount),
			OutOfStockCount: toInt64(invSummary.OutOfStockCount),
			Items:           lowItems,
		},
		RecentSales:    recentSales,
		RecentIncomes:  recentIncomes,
		RecentExpenses: recentExpenses,
	}, nil
}

func (s *service) GetSalesReport(ctx context.Context, businessID, storeID, period, startDate, endDate, cashierID string) (*SalesReportResponse, error) {
	storeNull, err := s.resolveStoreFilter(ctx, businessID, storeID)
	if err != nil {
		return nil, err
	}
	dr, loc, err := s.resolveBusinessRange(ctx, businessID, period, startDate, endDate)
	if err != nil {
		return nil, err
	}

	var cashierNull sql.NullString
	if strings.TrimSpace(cashierID) != "" {
		cashierNull = sql.NullString{String: strings.TrimSpace(cashierID), Valid: true}
	}

	agg, err := s.queries.GetSalesAggregation(ctx, db.GetSalesAggregationParams{
		BusinessID:  businessID,
		CreatedAt:   dr.StartUTC,
		CreatedAt_2: dr.EndUTC,
		StoreID:     storeNull,
		CashierID:   cashierNull,
	})
	if err != nil {
		return nil, apperrors.InternalError(err)
	}

	totalItemsRaw, err := s.queries.GetTotalItemsSold(ctx, db.GetTotalItemsSoldParams{
		BusinessID:  businessID,
		CreatedAt:   dr.StartUTC,
		CreatedAt_2: dr.EndUTC,
		StoreID:     storeNull,
		CashierID:   cashierNull,
	})
	if err != nil {
		return nil, apperrors.InternalError(err)
	}

	completedCount := toInt64(agg.CompletedCount)
	netSales := toInt64(agg.NetSales)
	var avgTx int64
	if completedCount > 0 {
		avgTx = netSales / completedCount
	}

	salesTrendRows, err := s.queries.GetSalesForTrend(ctx, db.GetSalesForTrendParams{
		BusinessID:  businessID,
		CreatedAt:   dr.StartUTC,
		CreatedAt_2: dr.EndUTC,
		StoreID:     storeNull,
	})
	if err != nil {
		return nil, apperrors.InternalError(err)
	}

	pmRows, err := s.queries.GetSalesByPaymentMethod(ctx, db.GetSalesByPaymentMethodParams{
		BusinessID:  businessID,
		CreatedAt:   dr.StartUTC,
		CreatedAt_2: dr.EndUTC,
		StoreID:     storeNull,
	})
	if err != nil {
		return nil, apperrors.InternalError(err)
	}

	topRows, err := s.queries.GetTopSellingProducts(ctx, db.GetTopSellingProductsParams{
		BusinessID:  businessID,
		CreatedAt:   dr.StartUTC,
		CreatedAt_2: dr.EndUTC,
		StoreID:     storeNull,
		Limit:       10,
	})
	if err != nil {
		return nil, apperrors.InternalError(err)
	}

	topProducts := make([]TopProductItem, 0, len(topRows))
	for _, r := range topRows {
		topProducts = append(topProducts, TopProductItem{
			ProductID:    r.ProductID,
			ProductName:  r.ProductName,
			SKU:          r.Sku.String,
			QuantitySold: toDecimalString(r.QuantitySold),
			TotalSales:   toInt64(r.TotalSales),
		})
	}

	return &SalesReportResponse{
		Period:                  dr.Period,
		StartDate:               dr.StartDate.Format("2006-01-02"),
		EndDate:                 dr.EndDate.Format("2006-01-02"),
		TotalTransactions:       agg.TotalTransactions,
		CompletedCount:          completedCount,
		VoidedCount:             toInt64(agg.VoidedCount),
		GrossSubtotal:           toInt64(agg.GrossSubtotal),
		TotalDiscount:           toInt64(agg.TotalDiscount),
		NetSales:                netSales,
		TotalTax:                toInt64(agg.TotalTax),
		GrandTotal:              toInt64(agg.GrandTotal),
		AverageTransactionValue: avgTx,
		TotalItemsSold:          toDecimalString(totalItemsRaw),
		SalesByDay:              buildDailyTrend(dr, loc, salesTrendRows, nil, nil),
		SalesByPaymentMethod:    buildPaymentDistribution(pmRows),
		BestSellingProducts:     topProducts,
	}, nil
}

func (s *service) GetIncomeReport(ctx context.Context, businessID, storeID, period, startDate, endDate, categoryID string) (*IncomeReportResponse, error) {
	storeNull, err := s.resolveStoreFilter(ctx, businessID, storeID)
	if err != nil {
		return nil, err
	}
	dr, _, err := s.resolveBusinessRange(ctx, businessID, period, startDate, endDate)
	if err != nil {
		return nil, err
	}

	var catNull sql.NullString
	if strings.TrimSpace(categoryID) != "" {
		catNull = sql.NullString{String: strings.TrimSpace(categoryID), Valid: true}
	}

	totalAgg, err := s.queries.GetOtherIncomeTotal(ctx, db.GetOtherIncomeTotalParams{
		BusinessID:   businessID,
		IncomeDate:   dr.StartDate,
		IncomeDate_2: dr.EndDate,
		StoreID:      storeNull,
		CategoryID:   catNull,
	})
	if err != nil {
		return nil, apperrors.InternalError(err)
	}

	catRows, err := s.queries.GetIncomeBreakdownByCategory(ctx, db.GetIncomeBreakdownByCategoryParams{
		BusinessID:   businessID,
		IncomeDate:   dr.StartDate,
		IncomeDate_2: dr.EndDate,
	})
	if err != nil {
		return nil, apperrors.InternalError(err)
	}

	totalAmount := toInt64(totalAgg.TotalAmount)
	return &IncomeReportResponse{
		Period:      dr.Period,
		StartDate:   dr.StartDate.Format("2006-01-02"),
		EndDate:     dr.EndDate.Format("2006-01-02"),
		TotalCount:  totalAgg.TotalCount,
		TotalAmount: totalAmount,
		ByCategory:  buildCategoryBreakdownFromIncomes(catRows, totalAmount),
	}, nil
}

func (s *service) GetExpenseReport(ctx context.Context, businessID, storeID, period, startDate, endDate, categoryID string) (*ExpenseReportResponse, error) {
	storeNull, err := s.resolveStoreFilter(ctx, businessID, storeID)
	if err != nil {
		return nil, err
	}
	dr, _, err := s.resolveBusinessRange(ctx, businessID, period, startDate, endDate)
	if err != nil {
		return nil, err
	}

	var catNull sql.NullString
	if strings.TrimSpace(categoryID) != "" {
		catNull = sql.NullString{String: strings.TrimSpace(categoryID), Valid: true}
	}

	totalAgg, err := s.queries.GetExpensesTotal(ctx, db.GetExpensesTotalParams{
		BusinessID:    businessID,
		ExpenseDate:   dr.StartDate,
		ExpenseDate_2: dr.EndDate,
		StoreID:       storeNull,
		CategoryID:    catNull,
	})
	if err != nil {
		return nil, apperrors.InternalError(err)
	}

	catRows, err := s.queries.GetExpenseBreakdownByCategory(ctx, db.GetExpenseBreakdownByCategoryParams{
		BusinessID:    businessID,
		ExpenseDate:   dr.StartDate,
		ExpenseDate_2: dr.EndDate,
		StoreID:       storeNull,
	})
	if err != nil {
		return nil, apperrors.InternalError(err)
	}

	totalAmount := toInt64(totalAgg.TotalAmount)
	return &ExpenseReportResponse{
		Period:      dr.Period,
		StartDate:   dr.StartDate.Format("2006-01-02"),
		EndDate:     dr.EndDate.Format("2006-01-02"),
		TotalCount:  totalAgg.TotalCount,
		TotalAmount: totalAmount,
		ByCategory:  buildCategoryBreakdownFromExpenses(catRows, totalAmount),
	}, nil
}

func (s *service) GetProfitLossReport(ctx context.Context, businessID, storeID, period, startDate, endDate string) (*ProfitLossReportResponse, error) {
	storeNull, err := s.resolveStoreFilter(ctx, businessID, storeID)
	if err != nil {
		return nil, err
	}
	dr, _, err := s.resolveBusinessRange(ctx, businessID, period, startDate, endDate)
	if err != nil {
		return nil, err
	}

	summary, err := s.buildSummary(ctx, businessID, storeNull, dr, false)
	if err != nil {
		return nil, err
	}

	expCatRows, err := s.queries.GetExpenseBreakdownByCategory(ctx, db.GetExpenseBreakdownByCategoryParams{
		BusinessID:    businessID,
		ExpenseDate:   dr.StartDate,
		ExpenseDate_2: dr.EndDate,
		StoreID:       storeNull,
	})
	if err != nil {
		return nil, apperrors.InternalError(err)
	}

	var estimatedCOGS int64
	if s.sqlDB != nil {
		_ = s.sqlDB.QueryRowContext(ctx, `
			SELECT COALESCE(CAST(SUM(ROUND(si.quantity * si.cost_price_snapshot)) AS SIGNED), 0)
			FROM sale_items si
			INNER JOIN sales s ON s.id = si.sale_id
			WHERE s.business_id = ?
			  AND s.status = 'COMPLETED'
			  AND s.created_at >= ?
			  AND s.created_at <= ?
			  AND (? IS NULL OR s.store_id = ?)
		`, businessID, dr.StartUTC, dr.EndUTC, storeNull, storeNull).Scan(&estimatedCOGS)
	}
	grossProfit := summary.NetSales - estimatedCOGS
	grossMarginPct := 0.0
	if summary.NetSales > 0 {
		grossMarginPct = float64(grossProfit) * 100.0 / float64(summary.NetSales)
	}

	return &ProfitLossReportResponse{
		Period:    dr.Period,
		StartDate: dr.StartDate.Format("2006-01-02"),
		EndDate:   dr.EndDate.Format("2006-01-02"),
		Revenue: ProfitLossRevenue{
			NetSales:     summary.NetSales,
			OtherIncome:  summary.OtherIncome,
			TotalRevenue: summary.TotalRevenue,
		},
		EstimatedCOGS:  estimatedCOGS,
		GrossProfit:    grossProfit,
		GrossMarginPct: grossMarginPct,
		Expenses: ProfitLossExpenses{
			TotalExpenses: summary.TotalExpenses,
			ByCategory:    buildCategoryBreakdownFromExpenses(expCatRows, summary.TotalExpenses),
		},
		EstimatedNetProfit: summary.EstimatedNetProfit,
		TotalTaxCollected:  summary.TotalTax,
		Disclaimer:         profitDisclaimer,
	}, nil
}

func buildDailyTrend(
	dr DateRange,
	loc *time.Location,
	sales []db.GetSalesForTrendRow,
	incomes []db.ListIncomesRow,
	expenses []db.ListExpensesRow,
) []TrendPoint {
	startLocal := dr.StartUTC.In(loc)
	endLocal := dr.EndUTC.In(loc)
	startDay := time.Date(startLocal.Year(), startLocal.Month(), startLocal.Day(), 0, 0, 0, 0, loc)
	endDay := time.Date(endLocal.Year(), endLocal.Month(), endLocal.Day(), 0, 0, 0, 0, loc)

	byDate := make(map[string]*TrendPoint)
	var orderedDates []string
	for cur := startDay; !cur.After(endDay); cur = cur.AddDate(0, 0, 1) {
		key := cur.Format("2006-01-02")
		orderedDates = append(orderedDates, key)
		byDate[key] = &TrendPoint{Date: key}
	}

	for _, s := range sales {
		key := s.CreatedAt.In(loc).Format("2006-01-02")
		if pt, ok := byDate[key]; ok {
			pt.NetSales += int64(s.NetSales)
			pt.GrandTotal += s.GrandTotal
		}
	}
	for _, i := range incomes {
		key := i.IncomeDate.Format("2006-01-02")
		if pt, ok := byDate[key]; ok {
			pt.OtherIncome += i.Amount
		}
	}
	for _, e := range expenses {
		key := e.ExpenseDate.Format("2006-01-02")
		if pt, ok := byDate[key]; ok {
			pt.Expenses += e.Amount
		}
	}

	result := make([]TrendPoint, 0, len(orderedDates))
	for _, d := range orderedDates {
		result = append(result, *byDate[d])
	}
	return result
}

func buildCategoryBreakdownFromExpenses(rows []db.GetExpenseBreakdownByCategoryRow, total int64) []CategoryBreakdownItem {
	items := make([]CategoryBreakdownItem, 0, len(rows))
	for _, r := range rows {
		amt := toInt64(r.TotalAmount)
		items = append(items, CategoryBreakdownItem{
			CategoryID:   r.CategoryID,
			CategoryName: r.CategoryName,
			EntryCount:   r.EntryCount,
			TotalAmount:  amt,
			Percentage:   computeSharePct(amt, total),
		})
	}
	return items
}

func buildCategoryBreakdownFromIncomes(rows []db.GetIncomeBreakdownByCategoryRow, total int64) []CategoryBreakdownItem {
	items := make([]CategoryBreakdownItem, 0, len(rows))
	for _, r := range rows {
		amt := toInt64(r.TotalAmount)
		items = append(items, CategoryBreakdownItem{
			CategoryID:   r.CategoryID,
			CategoryName: r.CategoryName,
			EntryCount:   r.EntryCount,
			TotalAmount:  amt,
			Percentage:   computeSharePct(amt, total),
		})
	}
	return items
}

func buildPaymentDistribution(rows []db.GetSalesByPaymentMethodRow) []PaymentMethodItem {
	var total int64
	for _, r := range rows {
		total += toInt64(r.TotalAmount)
	}
	items := make([]PaymentMethodItem, 0, len(rows))
	for _, r := range rows {
		amt := toInt64(r.TotalAmount)
		items = append(items, PaymentMethodItem{
			Code:         r.PaymentMethodCode,
			Name:         r.PaymentMethodName,
			PaymentCount: r.PaymentCount,
			TotalAmount:  amt,
			Percentage:   computeSharePct(amt, total),
		})
	}
	return items
}

func computeSharePct(part, total int64) float64 {
	if total <= 0 {
		return 0
	}
	pct := decimal.NewFromInt(part).
		Mul(decimal.NewFromInt(100)).
		Div(decimal.NewFromInt(total)).
		Round(2)
	f, _ := pct.Float64()
	return f
}

func toInt64(v interface{}) int64 {
	if v == nil {
		return 0
	}
	switch val := v.(type) {
	case int64:
		return val
	case int32:
		return int64(val)
	case int:
		return int64(val)
	case uint64:
		return int64(val)
	case []byte:
		s := strings.TrimSpace(string(val))
		if s == "" {
			return 0
		}
		if i, err := strconv.ParseInt(s, 10, 64); err == nil {
			return i
		}
		d, err := decimal.NewFromString(s)
		if err == nil {
			return d.Round(0).IntPart()
		}
		return 0
	case string:
		s := strings.TrimSpace(val)
		if s == "" {
			return 0
		}
		if i, err := strconv.ParseInt(s, 10, 64); err == nil {
			return i
		}
		d, err := decimal.NewFromString(s)
		if err == nil {
			return d.Round(0).IntPart()
		}
		return 0
	default:
		s := fmt.Sprintf("%v", val)
		d, err := decimal.NewFromString(s)
		if err == nil {
			return d.Round(0).IntPart()
		}
		return 0
	}
}

func toDecimalString(v interface{}) string {
	if v == nil {
		return "0.000"
	}
	switch val := v.(type) {
	case []byte:
		d, err := decimal.NewFromString(strings.TrimSpace(string(val)))
		if err == nil {
			return d.StringFixed(3)
		}
		return string(val)
	case string:
		d, err := decimal.NewFromString(strings.TrimSpace(val))
		if err == nil {
			return d.StringFixed(3)
		}
		return val
	default:
		d, err := decimal.NewFromString(fmt.Sprintf("%v", val))
		if err == nil {
			return d.StringFixed(3)
		}
		return "0.000"
	}
}
