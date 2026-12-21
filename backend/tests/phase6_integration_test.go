//go:build integration

package tests

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPhase6_Finance_Reports_Dashboard_RBAC_TenantIsolation(t *testing.T) {
	router, _, cleanup := setupPhase2TestServer(t)
	defer cleanup()

	bizA, cookiesA := registerTestOwner(t, router, "p6a")
	bizB, cookiesB := registerTestOwner(t, router, "p6b")
	headersA := map[string]string{"X-Business-ID": bizA}
	headersB := map[string]string{"X-Business-ID": bizB}

	// Set 10% tax on Business A
	require.Equal(t, http.StatusOK, doJSONReq(t, router, http.MethodPatch, "/api/v1/businesses/"+bizA, map[string]any{
		"name": "Bisnis P6", "category": "Retail", "tax_percentage": "10.00",
	}, cookiesA, headersA).Code)

	// 1. Default seeded income & expense categories exist
	recIncCats := doJSONReq(t, router, http.MethodGet, "/api/v1/income-categories", nil, cookiesA, headersA)
	require.Equal(t, http.StatusOK, recIncCats.Code)
	var incCatsResp struct {
		Data []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recIncCats.Body.Bytes(), &incCatsResp))
	require.NotEmpty(t, incCatsResp.Data)

	recExpCats := doJSONReq(t, router, http.MethodGet, "/api/v1/expense-categories", nil, cookiesA, headersA)
	require.Equal(t, http.StatusOK, recExpCats.Code)
	var expCatsResp struct {
		Data []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recExpCats.Body.Bytes(), &expCatsResp))
	require.NotEmpty(t, expCatsResp.Data)

	todayStr := time.Now().UTC().Add(7 * time.Hour).Format("2006-01-02")

	// 2. Create 2 manual incomes (one will be voided) -> Rp 50.000 active, Rp 25.000 voided
	recInc1 := doJSONReq(t, router, http.MethodPost, "/api/v1/incomes", map[string]any{
		"category_id":    incCatsResp.Data[0].ID,
		"amount":         50000,
		"description":    "Pendapatan sewa etalase",
		"income_date":    todayStr,
		"payment_method": "CASH",
	}, cookiesA, headersA)
	require.Equal(t, http.StatusCreated, recInc1.Code)
	var inc1Data struct {
		Data struct {
			ID           string `json:"id"`
			IncomeNumber string `json:"income_number"`
			Amount       int64  `json:"amount"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recInc1.Body.Bytes(), &inc1Data))
	assert.Regexp(t, `^INC-\d{8}-0001$`, inc1Data.Data.IncomeNumber)

	recInc2 := doJSONReq(t, router, http.MethodPost, "/api/v1/incomes", map[string]any{
		"category_id":    incCatsResp.Data[0].ID,
		"amount":         25000,
		"description":    "Salah input pemasukan",
		"income_date":    todayStr,
		"payment_method": "CASH",
	}, cookiesA, headersA)
	require.Equal(t, http.StatusCreated, recInc2.Code)
	var inc2Data struct {
		Data struct {
			ID           string `json:"id"`
			IncomeNumber string `json:"income_number"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recInc2.Body.Bytes(), &inc2Data))
	assert.Regexp(t, `^INC-\d{8}-0002$`, inc2Data.Data.IncomeNumber)

	// Void inc2
	require.Equal(t, http.StatusOK, doJSONReq(t, router, http.MethodPost, "/api/v1/incomes/"+inc2Data.Data.ID+"/void", nil, cookiesA, headersA).Code)

	// 3. Create 2 expenses (one will be voided) -> Rp 30.000 active, Rp 15.000 voided
	recExp1 := doJSONReq(t, router, http.MethodPost, "/api/v1/expenses", map[string]any{
		"category_id":    expCatsResp.Data[0].ID,
		"amount":         30000,
		"description":    "Beli plastik kemasan",
		"expense_date":   todayStr,
		"payment_method": "CASH",
	}, cookiesA, headersA)
	require.Equal(t, http.StatusCreated, recExp1.Code)
	var exp1Data struct {
		Data struct {
			ID            string `json:"id"`
			ExpenseNumber string `json:"expense_number"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recExp1.Body.Bytes(), &exp1Data))
	assert.Regexp(t, `^EXP-\d{8}-0001$`, exp1Data.Data.ExpenseNumber)

	recExp2 := doJSONReq(t, router, http.MethodPost, "/api/v1/expenses", map[string]any{
		"category_id":    expCatsResp.Data[0].ID,
		"amount":         15000,
		"description":    "Salah catat biaya",
		"expense_date":   todayStr,
		"payment_method": "CASH",
	}, cookiesA, headersA)
	require.Equal(t, http.StatusCreated, recExp2.Code)
	var exp2Data struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recExp2.Body.Bytes(), &exp2Data))
	require.Equal(t, http.StatusOK, doJSONReq(t, router, http.MethodPost, "/api/v1/expenses/"+exp2Data.Data.ID+"/void", nil, cookiesA, headersA).Code)

	// 4. Create product & do 2 POS sales: Sale 1 (COMPLETED, split payment + cash change), Sale 2 (VOIDED)
	prodID := createTestProduct(t, router, bizA, cookiesA, "Kopi P6", "1.000") // selling_price = 15000
	require.Equal(t, http.StatusOK, doJSONReq(t, router, http.MethodPost, "/api/v1/inventory/stock-in", map[string]any{
		"product_id": prodID, "quantity": "10.000", "notes": "Init",
	}, cookiesA, headersA).Code)

	recPM := doJSONReq(t, router, http.MethodGet, "/api/v1/payment-methods", nil, cookiesA, headersA)
	require.Equal(t, http.StatusOK, recPM.Code)
	var pmResp struct {
		Data []struct {
			ID   string `json:"id"`
			Code string `json:"code"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recPM.Body.Bytes(), &pmResp))
	pmMap := map[string]string{}
	for _, m := range pmResp.Data {
		pmMap[m.Code] = m.ID
	}

	// Sale 1: 6 x 10.000 = 60.000 subtotal; discount 10.000 -> net_sales 50.000; tax 10% = 5.000; grand_total = 55.000
	// Split payment: CASH 30.000 (cash_received 50.000, change 20.000) + QRIS 25.000
	sale1Headers := map[string]string{"X-Business-ID": bizA, "Idempotency-Key": uuid.NewString()}
	recSale1 := doJSONReq(t, router, http.MethodPost, "/api/v1/pos/checkout", map[string]any{
		"discount_type":  "FIXED",
		"discount_value": "10000",
		"items": []map[string]any{
			{"product_id": prodID, "quantity": "6.000"},
		},
		"payments": []map[string]any{
			{"payment_method_id": pmMap["CASH"], "amount": 30000, "cash_received": 50000},
			{"payment_method_id": pmMap["QRIS"], "amount": 25000, "reference_number": "QRIS-P6-1"},
		},
	}, cookiesA, sale1Headers)
	require.Equal(t, http.StatusCreated, recSale1.Code, recSale1.Body.String())

	// Sale 2: 2 x 10.000 = 20.000; tax 10% = 2.000; grand_total = 22.000 -> VOIDED (must NOT appear in Net Sales or Tax)
	sale2Headers := map[string]string{"X-Business-ID": bizA, "Idempotency-Key": uuid.NewString()}
	recSale2 := doJSONReq(t, router, http.MethodPost, "/api/v1/pos/checkout", map[string]any{
		"discount_type":  "NONE",
		"discount_value": "0",
		"items": []map[string]any{
			{"product_id": prodID, "quantity": "2.000"},
		},
		"payments": []map[string]any{
			{"payment_method_id": pmMap["CASH"], "amount": 22000, "cash_received": 22000},
		},
	}, cookiesA, sale2Headers)
	require.Equal(t, http.StatusCreated, recSale2.Code, recSale2.Body.String())
	var sale2Resp struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recSale2.Body.Bytes(), &sale2Resp))
	require.Equal(t, http.StatusOK, doJSONReq(t, router, http.MethodPost, "/api/v1/transactions/"+sale2Resp.Data.ID+"/void", map[string]any{
		"reason": "Batal uji coba",
		"items": []map[string]any{
			{"product_id": prodID, "restock": true},
		},
	}, cookiesA, headersA).Code)

	// Ensure NO auto-income was created by checkout
	recIncList := doJSONReq(t, router, http.MethodGet, "/api/v1/incomes", nil, cookiesA, headersA)
	require.Equal(t, http.StatusOK, recIncList.Code)
	var incListResp struct {
		Meta struct {
			Total int64 `json:"total"`
		} `json:"meta"`
	}
	require.NoError(t, json.Unmarshal(recIncList.Body.Bytes(), &incListResp))
	assert.Equal(t, int64(2), incListResp.Meta.Total)

	// 5. Verify Financial Overview & P&L calculations
	// Net Sales = 50.000, Other Income = 50.000, Total Revenue = 100.000
	// Total Expenses = 30.000, Estimated Net Profit = 70.000, Total Tax = 5.000
	recOverview := doJSONReq(t, router, http.MethodGet, "/api/v1/finance/overview?period=today", nil, cookiesA, headersA)
	require.Equal(t, http.StatusOK, recOverview.Code)
	var overviewResp struct {
		Data struct {
			NetSales            int64 `json:"net_sales"`
			OtherIncome         int64 `json:"other_income"`
			TotalRevenue        int64 `json:"total_revenue"`
			TotalExpenses       int64 `json:"total_expenses"`
			EstimatedNetProfit  int64 `json:"estimated_net_profit"`
			TotalTax            int64 `json:"total_tax"`
			CompletedSalesCount int64 `json:"completed_sales_count"`
			VoidedSalesCount    int64 `json:"voided_sales_count"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recOverview.Body.Bytes(), &overviewResp))
	assert.Equal(t, int64(50000), overviewResp.Data.NetSales)
	assert.Equal(t, int64(50000), overviewResp.Data.OtherIncome)
	assert.Equal(t, int64(100000), overviewResp.Data.TotalRevenue)
	assert.Equal(t, int64(30000), overviewResp.Data.TotalExpenses)
	assert.Equal(t, int64(70000), overviewResp.Data.EstimatedNetProfit)
	assert.Equal(t, int64(5000), overviewResp.Data.TotalTax)
	assert.Equal(t, int64(1), overviewResp.Data.CompletedSalesCount)
	assert.Equal(t, int64(1), overviewResp.Data.VoidedSalesCount)

	// Verify Dashboard Summary, Sales Report, Income Report, Expense Report, Profit & Loss, Audit Logs
	recDash := doJSONReq(t, router, http.MethodGet, "/api/v1/dashboard/summary?period=today", nil, cookiesA, headersA)
	require.Equal(t, http.StatusOK, recDash.Code, recDash.Body.String())
	require.Equal(t, http.StatusOK, doJSONReq(t, router, http.MethodGet, "/api/v1/reports/sales?period=today", nil, cookiesA, headersA).Code)
	require.Equal(t, http.StatusOK, doJSONReq(t, router, http.MethodGet, "/api/v1/reports/income?period=today", nil, cookiesA, headersA).Code)
	require.Equal(t, http.StatusOK, doJSONReq(t, router, http.MethodGet, "/api/v1/reports/expenses?period=today", nil, cookiesA, headersA).Code)
	require.Equal(t, http.StatusOK, doJSONReq(t, router, http.MethodGet, "/api/v1/reports/profit-loss?period=today", nil, cookiesA, headersA).Code)
	require.Equal(t, http.StatusOK, doJSONReq(t, router, http.MethodGet, "/api/v1/audit-logs", nil, cookiesA, headersA).Code)

	// 6. Tenant Isolation: Business B cannot access Business A income/expense or see Business A totals
	require.Equal(t, http.StatusNotFound, doJSONReq(t, router, http.MethodGet, "/api/v1/incomes/"+inc1Data.Data.ID, nil, cookiesB, headersB).Code)
	require.Equal(t, http.StatusNotFound, doJSONReq(t, router, http.MethodGet, "/api/v1/expenses/"+exp1Data.Data.ID, nil, cookiesB, headersB).Code)

	recOverviewB := doJSONReq(t, router, http.MethodGet, "/api/v1/finance/overview?period=today", nil, cookiesB, headersB)
	require.Equal(t, http.StatusOK, recOverviewB.Code)
	var overviewBResp struct {
		Data struct {
			NetSales     int64 `json:"net_sales"`
			TotalRevenue int64 `json:"total_revenue"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recOverviewB.Body.Bytes(), &overviewBResp))
	assert.Equal(t, int64(0), overviewBResp.Data.NetSales)
	assert.Equal(t, int64(0), overviewBResp.Data.TotalRevenue)

	// 7. RBAC: Cashier cannot access finance, reports, dashboard, or audit logs
	cashierEmail := fmt.Sprintf("p6cashier_%d@example.com", time.Now().UnixNano())
	require.Equal(t, http.StatusCreated, doJSONReq(t, router, http.MethodPost, "/api/v1/businesses/"+bizA+"/members", map[string]any{
		"name": "Cashier P6", "email": cashierEmail, "temporary_password": "TempPassword123!",
	}, cookiesA, headersA).Code)
	recLoginC := doJSONReq(t, router, http.MethodPost, "/api/v1/auth/login", map[string]any{
		"email": cashierEmail, "password": "TempPassword123!",
	}, nil, nil)
	cashierCookies := recLoginC.Result().Cookies()
	require.Equal(t, http.StatusOK, doJSONReq(t, router, http.MethodPost, "/api/v1/auth/change-password", map[string]any{
		"old_password": "TempPassword123!", "new_password": "NewPassword123!", "new_password_confirmation": "NewPassword123!",
	}, cashierCookies, nil).Code)

	assert.Equal(t, http.StatusForbidden, doJSONReq(t, router, http.MethodGet, "/api/v1/incomes", nil, cashierCookies, headersA).Code)
	assert.Equal(t, http.StatusForbidden, doJSONReq(t, router, http.MethodGet, "/api/v1/expenses", nil, cashierCookies, headersA).Code)
	assert.Equal(t, http.StatusForbidden, doJSONReq(t, router, http.MethodGet, "/api/v1/finance/overview", nil, cashierCookies, headersA).Code)
	assert.Equal(t, http.StatusForbidden, doJSONReq(t, router, http.MethodGet, "/api/v1/dashboard/summary", nil, cashierCookies, headersA).Code)
	assert.Equal(t, http.StatusForbidden, doJSONReq(t, router, http.MethodGet, "/api/v1/reports/profit-loss", nil, cashierCookies, headersA).Code)
	assert.Equal(t, http.StatusForbidden, doJSONReq(t, router, http.MethodGet, "/api/v1/audit-logs", nil, cashierCookies, headersA).Code)
}
