//go:build integration

package tests

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func businessTodayDate(t *testing.T, timezone string) string {
	t.Helper()
	loc, err := time.LoadLocation(timezone)
	require.NoError(t, err, "failed to load timezone %s", timezone)
	return time.Now().UTC().In(loc).Format("2006-01-02")
}

func TestDashboardStoreScopeAndDataIntegrity(t *testing.T) {
	router, _, cleanup := setupPhase2TestServer(t)
	defer cleanup()

	bizID, ownerCookies := registerTestOwner(t, router, "dash_scope_owner")
	headers := map[string]string{"X-Business-ID": bizID}

	recStores := doJSONReq(t, router, http.MethodGet, "/api/v1/stores", nil, ownerCookies, headers)
	require.Equal(t, http.StatusOK, recStores.Code)
	var storesResp struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recStores.Body.Bytes(), &storesResp))
	require.NotEmpty(t, storesResp.Data)
	storeA := storesResp.Data[0].ID

	recBranch := doJSONReq(t, router, http.MethodPost, "/api/v1/stores", map[string]any{
		"name": "Cabang B Dash", "code": "CBD-01",
	}, ownerCookies, headers)
	require.Equal(t, http.StatusCreated, recBranch.Code, recBranch.Body.String())
	var branchResp struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recBranch.Body.Bytes(), &branchResp))
	storeB := branchResp.Data.ID

	prodID := createTestProduct(t, router, bizID, ownerCookies, "Produk Dash Scope", "10.000")
	require.Equal(t, http.StatusOK, doJSONReq(t, router, http.MethodPost, "/api/v1/inventory/stock-in", map[string]any{
		"store_id": storeA, "product_id": prodID, "quantity": "20.000", "notes": "Init A",
	}, ownerCookies, headers).Code)
	require.Equal(t, http.StatusOK, doJSONReq(t, router, http.MethodPost, "/api/v1/inventory/stock-in", map[string]any{
		"store_id": storeB, "product_id": prodID, "quantity": "20.000", "notes": "Init B",
	}, ownerCookies, headers).Code)

	recPM := doJSONReq(t, router, http.MethodGet, "/api/v1/payment-methods", nil, ownerCookies, headers)
	require.Equal(t, http.StatusOK, recPM.Code)
	var pmResp struct {
		Data []struct {
			ID   string `json:"id"`
			Code string `json:"code"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recPM.Body.Bytes(), &pmResp))
	var cashID string
	for _, m := range pmResp.Data {
		if m.Code == "CASH" {
			cashID = m.ID
		}
	}
	require.NotEmpty(t, cashID)

	// Sale on Cabang A: 10,000; Cabang B: 20,000
	require.Equal(t, http.StatusCreated, doJSONReq(t, router, http.MethodPost, "/api/v1/pos/checkout", map[string]any{
		"store_id": storeA, "discount_type": "NONE", "discount_value": "0",
		"items":    []map[string]any{{"product_id": prodID, "quantity": "1.000"}},
		"payments": []map[string]any{{"payment_method_id": cashID, "amount": 10000, "cash_received": 10000}},
	}, ownerCookies, map[string]string{"X-Business-ID": bizID, "Idempotency-Key": uuid.NewString()}).Code)

	require.Equal(t, http.StatusCreated, doJSONReq(t, router, http.MethodPost, "/api/v1/pos/checkout", map[string]any{
		"store_id": storeB, "discount_type": "NONE", "discount_value": "0",
		"items":    []map[string]any{{"product_id": prodID, "quantity": "2.000"}},
		"payments": []map[string]any{{"payment_method_id": cashID, "amount": 20000, "cash_received": 20000}},
	}, ownerCookies, map[string]string{"X-Business-ID": bizID, "Idempotency-Key": uuid.NewString()}).Code)

	today := businessTodayDate(t, "Asia/Jakarta")

	// Income Cabang A: 30,000; Cabang B: 40,000
	recIncA := doJSONReq(t, router, http.MethodPost, "/api/v1/incomes", map[string]any{
		"store_id": storeA, "amount": 30000, "description": "Income Cabang A",
		"income_date": today, "payment_method": "CASH",
	}, ownerCookies, headers)
	require.Equal(t, http.StatusCreated, recIncA.Code, recIncA.Body.String())

	recIncB := doJSONReq(t, router, http.MethodPost, "/api/v1/incomes", map[string]any{
		"store_id": storeB, "amount": 40000, "description": "Income Cabang B",
		"income_date": today, "payment_method": "CASH",
	}, ownerCookies, headers)
	require.Equal(t, http.StatusCreated, recIncB.Code, recIncB.Body.String())

	// Distinct expense categories for Cabang A & B
	createExpCat := func(name string) string {
		rec := doJSONReq(t, router, http.MethodPost, "/api/v1/expense-categories", map[string]any{
			"name": name,
		}, ownerCookies, headers)
		require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
		var resp struct {
			Data struct {
				ID string `json:"id"`
			} `json:"data"`
		}
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
		return resp.Data.ID
	}
	expCatA := createExpCat("Operasional A")
	expCatB := createExpCat("Operasional B")

	recExpA := doJSONReq(t, router, http.MethodPost, "/api/v1/expenses", map[string]any{
		"store_id": storeA, "category_id": expCatA, "amount": 5000, "description": "Expense Cabang A",
		"expense_date": today, "payment_method": "CASH",
	}, ownerCookies, headers)
	require.Equal(t, http.StatusCreated, recExpA.Code, recExpA.Body.String())

	recExpB := doJSONReq(t, router, http.MethodPost, "/api/v1/expenses", map[string]any{
		"store_id": storeB, "category_id": expCatB, "amount": 7000, "description": "Expense Cabang B",
		"expense_date": today, "payment_method": "CASH",
	}, ownerCookies, headers)
	require.Equal(t, http.StatusCreated, recExpB.Code, recExpB.Body.String())

	type dashPayload struct {
		Data struct {
			Summary struct {
				NetSales      int64 `json:"net_sales"`
				OtherIncome   int64 `json:"other_income"`
				TotalRevenue  int64 `json:"total_revenue"`
				TotalExpenses int64 `json:"total_expenses"`
			} `json:"summary"`
			SalesTrend []struct {
				NetSales    int64 `json:"net_sales"`
				OtherIncome int64 `json:"other_income"`
				Expenses    int64 `json:"expenses"`
			} `json:"sales_trend"`
			ExpenseByCategory []struct {
				CategoryName string `json:"category_name"`
				TotalAmount  int64  `json:"total_amount"`
			} `json:"expense_by_category"`
			RecentSales []struct {
				GrandTotal int64 `json:"grand_total"`
			} `json:"recent_sales"`
			RecentIncomes []struct {
				Description string `json:"description"`
				Amount      int64  `json:"amount"`
			} `json:"recent_incomes"`
			RecentExpenses []struct {
				Description string `json:"description"`
				Amount      int64  `json:"amount"`
			} `json:"recent_expenses"`
		} `json:"data"`
	}

	fetchDash := func(cookies []*http.Cookie, query string) dashPayload {
		rec := doJSONReq(t, router, http.MethodGet, "/api/v1/dashboard/summary"+query, nil, cookies, headers)
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		var p dashPayload
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &p))
		return p
	}

	t.Run("Owner_CabangA_ScopedOnlyToCabangA", func(t *testing.T) {
		d := fetchDash(ownerCookies, "?period=today&store_id="+storeA)
		assert.Equal(t, int64(10000), d.Data.Summary.NetSales)
		assert.Equal(t, int64(30000), d.Data.Summary.OtherIncome)
		assert.Equal(t, int64(40000), d.Data.Summary.TotalRevenue)
		assert.Equal(t, int64(5000), d.Data.Summary.TotalExpenses)

		require.Len(t, d.Data.SalesTrend, 1)
		assert.Equal(t, int64(10000), d.Data.SalesTrend[0].NetSales)
		assert.Equal(t, int64(30000), d.Data.SalesTrend[0].OtherIncome)
		assert.Equal(t, int64(5000), d.Data.SalesTrend[0].Expenses)

		require.Len(t, d.Data.ExpenseByCategory, 1)
		assert.Equal(t, "Operasional A", d.Data.ExpenseByCategory[0].CategoryName)
		assert.Equal(t, int64(5000), d.Data.ExpenseByCategory[0].TotalAmount)

		require.Len(t, d.Data.RecentSales, 1)
		assert.Equal(t, int64(10000), d.Data.RecentSales[0].GrandTotal)

		require.Len(t, d.Data.RecentIncomes, 1)
		assert.Equal(t, "Income Cabang A", d.Data.RecentIncomes[0].Description)

		require.Len(t, d.Data.RecentExpenses, 1)
		assert.Equal(t, "Expense Cabang A", d.Data.RecentExpenses[0].Description)
	})

	t.Run("Owner_CabangB_ScopedOnlyToCabangB", func(t *testing.T) {
		d := fetchDash(ownerCookies, "?period=today&store_id="+storeB)
		assert.Equal(t, int64(20000), d.Data.Summary.NetSales)
		assert.Equal(t, int64(40000), d.Data.Summary.OtherIncome)
		assert.Equal(t, int64(60000), d.Data.Summary.TotalRevenue)
		assert.Equal(t, int64(7000), d.Data.Summary.TotalExpenses)

		require.Len(t, d.Data.SalesTrend, 1)
		assert.Equal(t, int64(20000), d.Data.SalesTrend[0].NetSales)
		assert.Equal(t, int64(40000), d.Data.SalesTrend[0].OtherIncome)
		assert.Equal(t, int64(7000), d.Data.SalesTrend[0].Expenses)

		require.Len(t, d.Data.ExpenseByCategory, 1)
		assert.Equal(t, "Operasional B", d.Data.ExpenseByCategory[0].CategoryName)
		assert.Equal(t, int64(7000), d.Data.ExpenseByCategory[0].TotalAmount)

		require.Len(t, d.Data.RecentSales, 1)
		assert.Equal(t, int64(20000), d.Data.RecentSales[0].GrandTotal)

		require.Len(t, d.Data.RecentIncomes, 1)
		assert.Equal(t, "Income Cabang B", d.Data.RecentIncomes[0].Description)

		require.Len(t, d.Data.RecentExpenses, 1)
		assert.Equal(t, "Expense Cabang B", d.Data.RecentExpenses[0].Description)
	})

	t.Run("Owner_ALL_AggregatesAllStores", func(t *testing.T) {
		for _, q := range []string{"?period=today&store_id=ALL", "?period=today"} {
			d := fetchDash(ownerCookies, q)
			assert.Equal(t, int64(30000), d.Data.Summary.NetSales)
			assert.Equal(t, int64(70000), d.Data.Summary.OtherIncome)
			assert.Equal(t, int64(100000), d.Data.Summary.TotalRevenue)
			assert.Equal(t, int64(12000), d.Data.Summary.TotalExpenses)
			assert.Len(t, d.Data.ExpenseByCategory, 2)
			assert.Len(t, d.Data.RecentSales, 2)
			assert.Len(t, d.Data.RecentIncomes, 2)
			assert.Len(t, d.Data.RecentExpenses, 2)
		}
	})

	mgrCookies := createStaffMemberAndLogin(t, router, bizID, ownerCookies, "STORE_MANAGER", storeA, "dash_mgr_a")

	t.Run("StoreManager_RestrictedToAuthorizedStoreAcrossAllWidgets", func(t *testing.T) {
		for _, q := range []string{"?period=today", "?period=today&store_id=ALL"} {
			d := fetchDash(mgrCookies, q)
			assert.Equal(t, int64(10000), d.Data.Summary.NetSales)
			assert.Equal(t, int64(30000), d.Data.Summary.OtherIncome)
			assert.Equal(t, int64(5000), d.Data.Summary.TotalExpenses)
			require.Len(t, d.Data.ExpenseByCategory, 1)
			assert.Equal(t, "Operasional A", d.Data.ExpenseByCategory[0].CategoryName)
			require.Len(t, d.Data.RecentSales, 1)
			assert.Equal(t, int64(10000), d.Data.RecentSales[0].GrandTotal)
			require.Len(t, d.Data.RecentIncomes, 1)
			assert.Equal(t, "Income Cabang A", d.Data.RecentIncomes[0].Description)
			require.Len(t, d.Data.RecentExpenses, 1)
			assert.Equal(t, "Expense Cabang A", d.Data.RecentExpenses[0].Description)
		}

		recDenied := doJSONReq(t, router, http.MethodGet, "/api/v1/dashboard/summary?period=today&store_id="+storeB, nil, mgrCookies, headers)
		assert.Equal(t, http.StatusForbidden, recDenied.Code)
		assert.Contains(t, recDenied.Body.String(), "STORE_ACCESS_DENIED")
	})
}
