//go:build integration

package tests

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func createTestProduct(t *testing.T, router http.Handler, bizID string, cookies []*http.Cookie, name, minStock string) string {
	t.Helper()
	rec := doJSONReq(t, router, http.MethodPost, "/api/v1/products", map[string]any{
		"name":           name,
		"purchase_price": 5000,
		"selling_price":  10000,
		"unit":           "pcs",
		"minimum_stock":  minStock,
	}, cookies, map[string]string{"X-Business-ID": bizID})
	require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())

	var resp struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	return resp.Data.ID
}

func TestPhase4_Inventory_StockInOutAdjust_Concurrency_RBAC(t *testing.T) {
	router, db, cleanup := setupPhase2TestServer(t)
	defer cleanup()

	bizA, cookiesA := registerTestOwner(t, router, "p4a")
	bizB, cookiesB := registerTestOwner(t, router, "p4b")

	prodA := createTestProduct(t, router, bizA, cookiesA, "Produk Uji P4", "5.000")
	prodInactive := createTestProduct(t, router, bizA, cookiesA, "Produk Nonaktif P4", "5.000")
	prodB := createTestProduct(t, router, bizB, cookiesB, "Produk Bisnis B", "5.000")

	require.Equal(t, http.StatusOK, doJSONReq(t, router, http.MethodDelete, "/api/v1/products/"+prodInactive, nil, cookiesA, map[string]string{"X-Business-ID": bizA}).Code)

	// 1. Stock In Validation & Execution
	assert.Equal(t, http.StatusBadRequest, doJSONReq(t, router, http.MethodPost, "/api/v1/inventory/stock-in", map[string]any{
		"product_id": prodA, "quantity": "0",
	}, cookiesA, map[string]string{"X-Business-ID": bizA}).Code)

	assert.Equal(t, http.StatusBadRequest, doJSONReq(t, router, http.MethodPost, "/api/v1/inventory/stock-in", map[string]any{
		"product_id": prodA, "quantity": "-5",
	}, cookiesA, map[string]string{"X-Business-ID": bizA}).Code)

	assert.Equal(t, http.StatusNotFound, doJSONReq(t, router, http.MethodPost, "/api/v1/inventory/stock-in", map[string]any{
		"product_id": prodB, "quantity": "5",
	}, cookiesA, map[string]string{"X-Business-ID": bizA}).Code)

	assert.Equal(t, http.StatusUnprocessableEntity, doJSONReq(t, router, http.MethodPost, "/api/v1/inventory/stock-in", map[string]any{
		"product_id": prodInactive, "quantity": "5",
	}, cookiesA, map[string]string{"X-Business-ID": bizA}).Code)

	recIn := doJSONReq(t, router, http.MethodPost, "/api/v1/inventory/stock-in", map[string]any{
		"product_id": prodA, "quantity": "10.500", "notes": "Stok awal",
	}, cookiesA, map[string]string{"X-Business-ID": bizA})
	require.Equal(t, http.StatusOK, recIn.Code, recIn.Body.String())
	assert.Contains(t, recIn.Body.String(), `"quantity":"10.500"`)

	// 2. Stock Out Validation & Execution
	assert.Equal(t, http.StatusBadRequest, doJSONReq(t, router, http.MethodPost, "/api/v1/inventory/stock-out", map[string]any{
		"product_id": prodA, "quantity": "2", "notes": "",
	}, cookiesA, map[string]string{"X-Business-ID": bizA}).Code)

	recInsufficient := doJSONReq(t, router, http.MethodPost, "/api/v1/inventory/stock-out", map[string]any{
		"product_id": prodA, "quantity": "20", "notes": "Rusak",
	}, cookiesA, map[string]string{"X-Business-ID": bizA})
	assert.Equal(t, http.StatusUnprocessableEntity, recInsufficient.Code)
	assert.Contains(t, recInsufficient.Body.String(), "INSUFFICIENT_STOCK")

	recOut := doJSONReq(t, router, http.MethodPost, "/api/v1/inventory/stock-out", map[string]any{
		"product_id": prodA, "quantity": "2.500", "notes": "Barang rusak",
	}, cookiesA, map[string]string{"X-Business-ID": bizA})
	require.Equal(t, http.StatusOK, recOut.Code)
	assert.Contains(t, recOut.Body.String(), `"quantity":"8.000"`)

	// 3. Stock Adjustment Validation & Execution
	assert.Equal(t, http.StatusUnprocessableEntity, doJSONReq(t, router, http.MethodPost, "/api/v1/inventory/adjustments", map[string]any{
		"product_id": prodA, "actual_quantity": "8", "notes": "Opname sama",
	}, cookiesA, map[string]string{"X-Business-ID": bizA}).Code)

	assert.Equal(t, http.StatusBadRequest, doJSONReq(t, router, http.MethodPost, "/api/v1/inventory/adjustments", map[string]any{
		"product_id": prodA, "actual_quantity": "-1", "notes": "Negatif",
	}, cookiesA, map[string]string{"X-Business-ID": bizA}).Code)

	recAdjDown := doJSONReq(t, router, http.MethodPost, "/api/v1/inventory/adjustments", map[string]any{
		"product_id": prodA, "actual_quantity": "5.000", "notes": "Selisih opname",
	}, cookiesA, map[string]string{"X-Business-ID": bizA})
	require.Equal(t, http.StatusOK, recAdjDown.Code)
	assert.Contains(t, recAdjDown.Body.String(), `"quantity":"5.000"`)

	// 4. Concurrency Test: Two simultaneous Stock Out of 4.000 on stock 5.000 -> only 1 succeeds!
	var wg sync.WaitGroup
	codes := make([]int, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			rec := doJSONReq(t, router, http.MethodPost, "/api/v1/inventory/stock-out", map[string]any{
				"product_id": prodA, "quantity": "4.000", "notes": "Concurrent out",
			}, cookiesA, map[string]string{"X-Business-ID": bizA})
			codes[idx] = rec.Code
		}(i)
	}
	wg.Wait()
	assert.ElementsMatch(t, []int{http.StatusOK, http.StatusUnprocessableEntity}, codes)

	var finalQty string
	require.NoError(t, db.QueryRow("SELECT quantity FROM inventories WHERE business_id = ? AND product_id = ?", bizA, prodA).Scan(&finalQty))
	assert.Equal(t, "1.000", finalQty)

	// Concurrency Test: Two simultaneous Stock In of 3.000 -> no lost update (final = 7.000)
	var wgIn sync.WaitGroup
	codesIn := make([]int, 2)
	for i := 0; i < 2; i++ {
		wgIn.Add(1)
		go func(idx int) {
			defer wgIn.Done()
			rec := doJSONReq(t, router, http.MethodPost, "/api/v1/inventory/stock-in", map[string]any{
				"product_id": prodA, "quantity": "3.000", "notes": "Concurrent in",
			}, cookiesA, map[string]string{"X-Business-ID": bizA})
			codesIn[idx] = rec.Code
		}(i)
	}
	wgIn.Wait()
	assert.Equal(t, []int{http.StatusOK, http.StatusOK}, codesIn)

	require.NoError(t, db.QueryRow("SELECT quantity FROM inventories WHERE business_id = ? AND product_id = ?", bizA, prodA).Scan(&finalQty))
	assert.Equal(t, "7.000", finalQty)

	// 5. Low Stock Monitoring (set stock to 3.000 <= minimum_stock 5.000, inactive excluded)
	require.Equal(t, http.StatusOK, doJSONReq(t, router, http.MethodPost, "/api/v1/inventory/adjustments", map[string]any{
		"product_id": prodA, "actual_quantity": "3.000", "notes": "Test low stock",
	}, cookiesA, map[string]string{"X-Business-ID": bizA}).Code)

	recLow := doJSONReq(t, router, http.MethodGet, "/api/v1/inventory/low-stock", nil, cookiesA, map[string]string{"X-Business-ID": bizA})
	require.Equal(t, http.StatusOK, recLow.Code)
	assert.Contains(t, recLow.Body.String(), "Produk Uji P4")
	assert.NotContains(t, recLow.Body.String(), "Produk Nonaktif P4")
	assert.NotContains(t, recLow.Body.String(), "Produk Bisnis B")

	// 6. Movement History Filtering & Tenant Isolation
	today := time.Now().UTC().Format("2006-01-02")
	recMov := doJSONReq(t, router, http.MethodGet, "/api/v1/inventory/movements?movement_type=ADJUSTMENT&start_date="+today+"&end_date="+today, nil, cookiesA, map[string]string{"X-Business-ID": bizA})
	require.Equal(t, http.StatusOK, recMov.Code)
	assert.Contains(t, recMov.Body.String(), "ADJUSTMENT")
	assert.NotContains(t, recMov.Body.String(), "Produk Bisnis B")

	// 7. RBAC: Cashier cannot mutate stock
	cashierEmail := fmt.Sprintf("p4cashier_%d@example.com", time.Now().UnixNano())
	require.Equal(t, http.StatusCreated, doJSONReq(t, router, http.MethodPost, "/api/v1/businesses/"+bizA+"/members", map[string]any{
		"name": "Cashier P4", "email": cashierEmail, "temporary_password": "TempPassword123!",
	}, cookiesA, map[string]string{"X-Business-ID": bizA}).Code)

	recLoginC := doJSONReq(t, router, http.MethodPost, "/api/v1/auth/login", map[string]any{
		"email": cashierEmail, "password": "TempPassword123!",
	}, nil, nil)
	cookiesC := recLoginC.Result().Cookies()
	require.Equal(t, http.StatusOK, doJSONReq(t, router, http.MethodPost, "/api/v1/auth/change-password", map[string]any{
		"old_password": "TempPassword123!", "new_password": "NewPassword123!", "new_password_confirmation": "NewPassword123!",
	}, cookiesC, nil).Code)

	assert.Equal(t, http.StatusOK, doJSONReq(t, router, http.MethodGet, "/api/v1/inventory", nil, cookiesC, map[string]string{"X-Business-ID": bizA}).Code)
	assert.Equal(t, http.StatusForbidden, doJSONReq(t, router, http.MethodPost, "/api/v1/inventory/stock-in", map[string]any{
		"product_id": prodA, "quantity": "1",
	}, cookiesC, map[string]string{"X-Business-ID": bizA}).Code)
	assert.Equal(t, http.StatusForbidden, doJSONReq(t, router, http.MethodPost, "/api/v1/inventory/stock-out", map[string]any{
		"product_id": prodA, "quantity": "1", "notes": "illegal",
	}, cookiesC, map[string]string{"X-Business-ID": bizA}).Code)
	assert.Equal(t, http.StatusForbidden, doJSONReq(t, router, http.MethodPost, "/api/v1/inventory/adjustments", map[string]any{
		"product_id": prodA, "actual_quantity": "1", "notes": "illegal",
	}, cookiesC, map[string]string{"X-Business-ID": bizA}).Code)
}
