//go:build integration

package tests

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPhase10_AdvancedReports_Analytics_Export_RBAC_TenantIsolation(t *testing.T) {
	router, _, cleanup := setupPhase2TestServer(t)
	defer cleanup()

	bizA, cookiesA := registerTestOwner(t, router, "p10a")
	bizB, cookiesB := registerTestOwner(t, router, "p10b")
	headersA := map[string]string{"X-Business-ID": bizA}
	headersB := map[string]string{"X-Business-ID": bizB}

	// 1. Setup stores: Main Store + Branch Store
	recStores := doJSONReq(t, router, http.MethodGet, "/api/v1/stores", nil, cookiesA, headersA)
	require.Equal(t, http.StatusOK, recStores.Code)
	var storesResp struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recStores.Body.Bytes(), &storesResp))
	require.Len(t, storesResp.Data, 1)
	mainStoreID := storesResp.Data[0].ID

	recBranch := doJSONReq(t, router, http.MethodPost, "/api/v1/stores", map[string]any{
		"name": "Cabang Kemang", "code": "KMG-01",
	}, cookiesA, headersA)
	require.Equal(t, http.StatusCreated, recBranch.Code)
	var branchResp struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recBranch.Body.Bytes(), &branchResp))
	branchID := branchResp.Data.ID

	// 2. Setup products:
	// - prod1: normal name, stocked in Main (10) and Branch (5)
	// - prod2: formula-injection name "=SUM(A1)" to verify CSV sanitization, out of stock (0)
	prod1ID := createTestProduct(t, router, bizA, cookiesA, "Kopi P10", "5.000")
	prod2ID := createTestProduct(t, router, bizA, cookiesA, "=SUM(A1)", "5.000")
	_ = prod2ID

	require.Equal(t, http.StatusOK, doJSONReq(t, router, http.MethodPost, "/api/v1/inventory/stock-in", map[string]any{
		"store_id": mainStoreID, "product_id": prod1ID, "quantity": "10.000", "notes": "Init Main",
	}, cookiesA, headersA).Code)
	require.Equal(t, http.StatusOK, doJSONReq(t, router, http.MethodPost, "/api/v1/inventory/stock-in", map[string]any{
		"store_id": branchID, "product_id": prod1ID, "quantity": "5.000", "notes": "Init Branch",
	}, cookiesA, headersA).Code)

	// 3. Setup Customer & Supplier + Purchase
	recCust := doJSONReq(t, router, http.MethodPost, "/api/v1/customers", map[string]any{
		"name": "Pelanggan Setia P10", "phone": "081111222333",
	}, cookiesA, headersA)
	require.Equal(t, http.StatusCreated, recCust.Code)
	var custResp struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recCust.Body.Bytes(), &custResp))
	custID := custResp.Data.ID

	recSup := doJSONReq(t, router, http.MethodPost, "/api/v1/suppliers", map[string]any{
		"name": "Supplier P10",
	}, cookiesA, headersA)
	require.Equal(t, http.StatusCreated, recSup.Code)
	var supResp struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recSup.Body.Bytes(), &supResp))

	todayStr := time.Now().UTC().Add(7 * time.Hour).Format("2006-01-02")
	recPur := doJSONReq(t, router, http.MethodPost, "/api/v1/purchases", map[string]any{
		"supplier_id":   supResp.Data.ID,
		"store_id":      mainStoreID,
		"purchase_date": todayStr,
		"items":         []map[string]any{{"product_id": prod1ID, "quantity": "4.000", "unit_cost": 5000}},
	}, cookiesA, headersA)
	require.Equal(t, http.StatusCreated, recPur.Code, recPur.Body.String())

	// 4. Setup Payment Method & Cashier
	recPM := doJSONReq(t, router, http.MethodGet, "/api/v1/payment-methods", nil, cookiesA, headersA)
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

	cashierEmail := fmt.Sprintf("p10cashier_%d@example.com", time.Now().UnixNano())
	require.Equal(t, http.StatusCreated, doJSONReq(t, router, http.MethodPost, "/api/v1/businesses/"+bizA+"/members", map[string]any{
		"name": "Kasir P10", "email": cashierEmail, "temporary_password": "TempPassword123!",
	}, cookiesA, headersA).Code)
	recLoginC := doJSONReq(t, router, http.MethodPost, "/api/v1/auth/login", map[string]any{
		"email": cashierEmail, "password": "TempPassword123!",
	}, nil, nil)
	cashierCookies := recLoginC.Result().Cookies()
	require.Equal(t, http.StatusOK, doJSONReq(t, router, http.MethodPost, "/api/v1/auth/change-password", map[string]any{
		"old_password": "TempPassword123!", "new_password": "NewPassword123!", "new_password_confirmation": "NewPassword123!",
	}, cashierCookies, nil).Code)

	// 5. Checkout:
	// - Main Store by Cashier: 3 units x 10.000 = 30.000 (COMPLETED, with customer)
	// - Main Store by Cashier: 1 unit x 10.000 = 10.000 -> VOIDED (must be excluded from net sales, counted in cashier voided_count)
	// - Branch Store by Owner: 2 units x 10.000 = 20.000 (COMPLETED)
	require.Equal(t, http.StatusCreated, doJSONReq(t, router, http.MethodPost, "/api/v1/pos/checkout", map[string]any{
		"store_id":       mainStoreID,
		"customer_id":    custID,
		"discount_type":  "NONE",
		"discount_value": "0",
		"items":          []map[string]any{{"product_id": prod1ID, "quantity": "3.000"}},
		"payments":       []map[string]any{{"payment_method_id": cashID, "amount": 30000, "cash_received": 30000}},
	}, cashierCookies, map[string]string{"X-Business-ID": bizA, "Idempotency-Key": uuid.NewString()}).Code)

	recVoidSale := doJSONReq(t, router, http.MethodPost, "/api/v1/pos/checkout", map[string]any{
		"store_id":       mainStoreID,
		"customer_id":    custID,
		"discount_type":  "NONE",
		"discount_value": "0",
		"items":          []map[string]any{{"product_id": prod1ID, "quantity": "1.000"}},
		"payments":       []map[string]any{{"payment_method_id": cashID, "amount": 10000, "cash_received": 10000}},
	}, cashierCookies, map[string]string{"X-Business-ID": bizA, "Idempotency-Key": uuid.NewString()})
	require.Equal(t, http.StatusCreated, recVoidSale.Code)
	var voidSaleResp struct {
		Data struct {
			ID    string `json:"id"`
			Items []struct {
				ID string `json:"id"`
			} `json:"items"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recVoidSale.Body.Bytes(), &voidSaleResp))
	require.Len(t, voidSaleResp.Data.Items, 1)

	require.Equal(t, http.StatusOK, doJSONReq(t, router, http.MethodPost, "/api/v1/transactions/"+voidSaleResp.Data.ID+"/void", map[string]any{
		"reason": "Salah input",
		"items":  []map[string]any{{"sale_item_id": voidSaleResp.Data.Items[0].ID, "restock": true}},
	}, cookiesA, headersA).Code)

	require.Equal(t, http.StatusCreated, doJSONReq(t, router, http.MethodPost, "/api/v1/pos/checkout", map[string]any{
		"store_id":       branchID,
		"discount_type":  "NONE",
		"discount_value": "0",
		"items":          []map[string]any{{"product_id": prod1ID, "quantity": "2.000"}},
		"payments":       []map[string]any{{"payment_method_id": cashID, "amount": 20000, "cash_received": 20000}},
	}, cookiesA, map[string]string{"X-Business-ID": bizA, "Idempotency-Key": uuid.NewString()}).Code)

	// 6. Verify Product Performance (5 units sold, 50.000 net sales, voided excluded)
	recProdPerf := doJSONReq(t, router, http.MethodGet, "/api/v1/reports/products/performance?period=this_year", nil, cookiesA, headersA)
	require.Equal(t, http.StatusOK, recProdPerf.Code, recProdPerf.Body.String())
	var prodPerfResp struct {
		Data struct {
			BestSelling []struct {
				ProductName string `json:"product_name"`
				TotalSales  int64  `json:"total_sales"`
			} `json:"best_selling"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recProdPerf.Body.Bytes(), &prodPerfResp))
	require.NotEmpty(t, prodPerfResp.Data.BestSelling)
	assert.Equal(t, "Kopi P10", prodPerfResp.Data.BestSelling[0].ProductName)
	assert.Equal(t, int64(50000), prodPerfResp.Data.BestSelling[0].TotalSales)

	// 7. Verify Inventory Analytics (valuation_supported = false, low_stock & out_of_stock populated)
	recInv := doJSONReq(t, router, http.MethodGet, "/api/v1/reports/inventory/analytics", nil, cookiesA, headersA)
	require.Equal(t, http.StatusOK, recInv.Code, recInv.Body.String())
	var invResp struct {
		Data struct {
			ValuationSupported bool   `json:"valuation_supported"`
			ValuationNote      string `json:"valuation_note"`
			OutOfStockCount    int64  `json:"out_of_stock_count"`
			LowStockCount      int64  `json:"low_stock_count"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recInv.Body.Bytes(), &invResp))
	assert.False(t, invResp.Data.ValuationSupported)
	assert.NotEmpty(t, invResp.Data.ValuationNote)
	assert.GreaterOrEqual(t, invResp.Data.OutOfStockCount, int64(2))

	// 8. Verify Purchase Analytics (4 x 5.000 = 20.000)
	recPurAn := doJSONReq(t, router, http.MethodGet, "/api/v1/reports/purchases/analytics?period=today", nil, cookiesA, headersA)
	require.Equal(t, http.StatusOK, recPurAn.Code, recPurAn.Body.String())
	var purAnResp struct {
		Data struct {
			TotalTransactions int64 `json:"total_transactions"`
			TotalPurchase     int64 `json:"total_purchase"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recPurAn.Body.Bytes(), &purAnResp))
	assert.Equal(t, int64(1), purAnResp.Data.TotalTransactions)
	assert.Equal(t, int64(20000), purAnResp.Data.TotalPurchase)

	// 9. Verify Customer Analytics (total = 1, top customer net sales = 30.000 excluding voided)
	recCustAn := doJSONReq(t, router, http.MethodGet, "/api/v1/reports/customers/analytics?period=today", nil, cookiesA, headersA)
	require.Equal(t, http.StatusOK, recCustAn.Code, recCustAn.Body.String())
	var custAnResp struct {
		Data struct {
			TotalCustomers int64 `json:"total_customers"`
			TopCustomers   []struct {
				CustomerName  string `json:"customer_name"`
				TotalNetSales int64  `json:"total_net_sales"`
			} `json:"top_customers"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recCustAn.Body.Bytes(), &custAnResp))
	assert.Equal(t, int64(1), custAnResp.Data.TotalCustomers)
	require.Len(t, custAnResp.Data.TopCustomers, 1)
	assert.Equal(t, int64(30000), custAnResp.Data.TopCustomers[0].TotalNetSales)

	// 10. Verify Store Comparison (2 stores ranked: Main 30.000 #1, Branch 20.000 #2)
	recStoreCmp := doJSONReq(t, router, http.MethodGet, "/api/v1/reports/stores/comparison?period=today", nil, cookiesA, headersA)
	require.Equal(t, http.StatusOK, recStoreCmp.Code, recStoreCmp.Body.String())
	var storeCmpResp struct {
		Data struct {
			Stores []struct {
				Rank     int   `json:"rank"`
				NetSales int64 `json:"net_sales"`
			} `json:"stores"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recStoreCmp.Body.Bytes(), &storeCmpResp))
	require.Len(t, storeCmpResp.Data.Stores, 2)
	assert.Equal(t, 1, storeCmpResp.Data.Stores[0].Rank)
	assert.Equal(t, int64(30000), storeCmpResp.Data.Stores[0].NetSales)
	assert.Equal(t, 2, storeCmpResp.Data.Stores[1].Rank)
	assert.Equal(t, int64(20000), storeCmpResp.Data.Stores[1].NetSales)

	// 11. Verify Cashier Performance (Kasir P10: 1 completed, 1 voided, 30.000 net sales)
	recCashier := doJSONReq(t, router, http.MethodGet, "/api/v1/reports/cashiers/performance?period=today", nil, cookiesA, headersA)
	require.Equal(t, http.StatusOK, recCashier.Code, recCashier.Body.String())
	var cashierPerfResp struct {
		Data struct {
			Cashiers []struct {
				CashierName    string `json:"cashier_name"`
				CompletedCount int64  `json:"completed_count"`
				VoidedCount    int64  `json:"voided_count"`
				TotalNetSales  int64  `json:"total_net_sales"`
			} `json:"cashiers"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recCashier.Body.Bytes(), &cashierPerfResp))
	var foundKasir bool
	for _, c := range cashierPerfResp.Data.Cashiers {
		if c.CashierName == "Kasir P10" {
			foundKasir = true
			assert.Equal(t, int64(1), c.CompletedCount)
			assert.Equal(t, int64(1), c.VoidedCount)
			assert.Equal(t, int64(30000), c.TotalNetSales)
		}
	}
	assert.True(t, foundKasir)

	// 12. Verify CSV Export & Formula Injection Sanitization
	recCSV := doJSONReq(t, router, http.MethodGet, "/api/v1/reports/exports/inventory", nil, cookiesA, headersA)
	require.Equal(t, http.StatusOK, recCSV.Code)
	assert.Contains(t, recCSV.Header().Get("Content-Type"), "text/csv")
	csvBody := recCSV.Body.String()
	assert.True(t, strings.Contains(csvBody, "'=SUM(A1)"), "expected formula cell to be sanitized, got: %s", csvBody)

	// Verify Financial, Incomes, and Expenses CSV Exports
	recFinCSV := doJSONReq(t, router, http.MethodGet, "/api/v1/reports/exports/financial?period=today", nil, cookiesA, headersA)
	require.Equal(t, http.StatusOK, recFinCSV.Code)
	assert.Contains(t, recFinCSV.Body.String(), "Estimasi Laba Bersih")
	assert.Contains(t, recFinCSV.Body.String(), "Margin Laba Bersih")

	recIncCSV := doJSONReq(t, router, http.MethodGet, "/api/v1/reports/exports/incomes?period=today", nil, cookiesA, headersA)
	require.Equal(t, http.StatusOK, recIncCSV.Code)
	assert.Contains(t, recIncCSV.Body.String(), "TOTAL PEMASUKAN LAIN")

	recExpCSV := doJSONReq(t, router, http.MethodGet, "/api/v1/reports/exports/expenses?period=today", nil, cookiesA, headersA)
	require.Equal(t, http.StatusOK, recExpCSV.Code)
	assert.Contains(t, recExpCSV.Body.String(), "TOTAL PENGELUARAN")

	// 13. Tenant Isolation: bizB sees 0 stores/sales from bizA
	recBizBCust := doJSONReq(t, router, http.MethodGet, "/api/v1/reports/customers/analytics?period=today", nil, cookiesB, headersB)
	require.Equal(t, http.StatusOK, recBizBCust.Code)
	var bizBCustResp struct {
		Data struct {
			TotalCustomers int64 `json:"total_customers"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recBizBCust.Body.Bytes(), &bizBCustResp))
	assert.Equal(t, int64(0), bizBCustResp.Data.TotalCustomers)

	// 14. RBAC: Cashier cannot access Phase 10 reports or CSV exports (403)
	assert.Equal(t, http.StatusForbidden, doJSONReq(t, router, http.MethodGet, "/api/v1/reports/products/performance", nil, cashierCookies, headersA).Code)
	assert.Equal(t, http.StatusForbidden, doJSONReq(t, router, http.MethodGet, "/api/v1/reports/inventory/analytics", nil, cashierCookies, headersA).Code)
	assert.Equal(t, http.StatusForbidden, doJSONReq(t, router, http.MethodGet, "/api/v1/reports/purchases/analytics", nil, cashierCookies, headersA).Code)
	assert.Equal(t, http.StatusForbidden, doJSONReq(t, router, http.MethodGet, "/api/v1/reports/customers/analytics", nil, cashierCookies, headersA).Code)
	assert.Equal(t, http.StatusForbidden, doJSONReq(t, router, http.MethodGet, "/api/v1/reports/stores/comparison", nil, cashierCookies, headersA).Code)
	assert.Equal(t, http.StatusForbidden, doJSONReq(t, router, http.MethodGet, "/api/v1/reports/cashiers/performance", nil, cashierCookies, headersA).Code)
	assert.Equal(t, http.StatusForbidden, doJSONReq(t, router, http.MethodGet, "/api/v1/reports/exports/sales", nil, cashierCookies, headersA).Code)
}
