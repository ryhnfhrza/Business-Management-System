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

func TestPhase9_MultiStore_StockTransfer_StoreAccess_Reports(t *testing.T) {
	router, db, cleanup := setupPhase2TestServer(t)
	defer cleanup()

	bizA, cookiesA := registerTestOwner(t, router, "p9a")
	bizB, cookiesB := registerTestOwner(t, router, "p9b")
	headersA := map[string]string{"X-Business-ID": bizA}
	headersB := map[string]string{"X-Business-ID": bizB}

	// 1. Get primary store (Main Store) & create Branch Store
	recStores := doJSONReq(t, router, http.MethodGet, "/api/v1/stores", nil, cookiesA, headersA)
	require.Equal(t, http.StatusOK, recStores.Code)
	var storesResp struct {
		Data []struct {
			ID        string `json:"id"`
			Code      string `json:"code"`
			IsPrimary bool   `json:"is_primary"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recStores.Body.Bytes(), &storesResp))
	require.Len(t, storesResp.Data, 1)
	mainStoreID := storesResp.Data[0].ID

	// Cannot deactivate the only active main store
	require.Equal(t, http.StatusUnprocessableEntity, doJSONReq(t, router, http.MethodPatch, "/api/v1/stores/"+mainStoreID+"/status", map[string]any{
		"status": "INACTIVE",
	}, cookiesA, headersA).Code)

	// Create branch store
	recBranch := doJSONReq(t, router, http.MethodPost, "/api/v1/stores", map[string]any{
		"name": "Cabang Makassar", "code": "MKS-01", "address": "Jl. Pettarani",
	}, cookiesA, headersA)
	require.Equal(t, http.StatusCreated, recBranch.Code, recBranch.Body.String())
	var branchResp struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recBranch.Body.Bytes(), &branchResp))
	branchID := branchResp.Data.ID

	// Duplicate store code rejected (409)
	require.Equal(t, http.StatusConflict, doJSONReq(t, router, http.MethodPost, "/api/v1/stores", map[string]any{
		"name": "Cabang Duplikat", "code": "MKS-01",
	}, cookiesA, headersA).Code)

	// 2. Create product -> inventory initialized to 0.000 in BOTH stores
	prodID := createTestProduct(t, router, bizA, cookiesA, "Kopi P9", "5.000")
	var invCount int
	require.NoError(t, db.QueryRow(`SELECT COUNT(*) FROM inventories WHERE business_id = ? AND product_id = ?`, bizA, prodID).Scan(&invCount))
	assert.Equal(t, 2, invCount)

	// Stock In 50.000 into Main Store
	require.Equal(t, http.StatusOK, doJSONReq(t, router, http.MethodPost, "/api/v1/inventory/stock-in", map[string]any{
		"store_id": mainStoreID, "product_id": prodID, "quantity": "50.000", "notes": "Stok Pusat",
	}, cookiesA, headersA).Code)

	// 3. Stock Transfer: Main Store -> Cabang Makassar (20.000)
	todayStr := time.Now().UTC().Add(7 * time.Hour).Format("2006-01-02")
	recTrf := doJSONReq(t, router, http.MethodPost, "/api/v1/stock-transfers", map[string]any{
		"from_store_id": mainStoreID,
		"to_store_id":   branchID,
		"transfer_date": todayStr,
		"notes":         "Kirim ke Makassar",
		"items":         []map[string]any{{"product_id": prodID, "quantity": "20.000"}},
	}, cookiesA, headersA)
	require.Equal(t, http.StatusCreated, recTrf.Code, recTrf.Body.String())
	var trfResp struct {
		Data struct {
			ID     string `json:"id"`
			Status string `json:"status"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recTrf.Body.Bytes(), &trfResp))
	assert.Equal(t, "DRAFT", trfResp.Data.Status)

	// Dispatch -> IN_TRANSIT (Main Store 50 -> 30, Branch still 0)
	require.Equal(t, http.StatusOK, doJSONReq(t, router, http.MethodPost, "/api/v1/stock-transfers/"+trfResp.Data.ID+"/dispatch", nil, cookiesA, headersA).Code)
	var mainQty, branchQty string
	require.NoError(t, db.QueryRow(`SELECT quantity FROM inventories WHERE store_id = ? AND product_id = ?`, mainStoreID, prodID).Scan(&mainQty))
	require.NoError(t, db.QueryRow(`SELECT quantity FROM inventories WHERE store_id = ? AND product_id = ?`, branchID, prodID).Scan(&branchQty))
	assert.Equal(t, "30.000", mainQty)
	assert.Equal(t, "0.000", branchQty)

	// Receive -> COMPLETED (Branch 0 -> 20)
	require.Equal(t, http.StatusOK, doJSONReq(t, router, http.MethodPost, "/api/v1/stock-transfers/"+trfResp.Data.ID+"/receive", nil, cookiesA, headersA).Code)
	require.NoError(t, db.QueryRow(`SELECT quantity FROM inventories WHERE store_id = ? AND product_id = ?`, branchID, prodID).Scan(&branchQty))
	assert.Equal(t, "20.000", branchQty)

	// Duplicate receive rejected
	require.Equal(t, http.StatusUnprocessableEntity, doJSONReq(t, router, http.MethodPost, "/api/v1/stock-transfers/"+trfResp.Data.ID+"/receive", nil, cookiesA, headersA).Code)

	// 4. POS Checkout on Branch Store (2 x 10.000 = 20.000) -> Branch stock 20 -> 18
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

	require.Equal(t, http.StatusCreated, doJSONReq(t, router, http.MethodPost, "/api/v1/pos/checkout", map[string]any{
		"store_id":       branchID,
		"discount_type":  "NONE",
		"discount_value": "0",
		"items":          []map[string]any{{"product_id": prodID, "quantity": "2.000"}},
		"payments":       []map[string]any{{"payment_method_id": cashID, "amount": 20000, "cash_received": 20000}},
	}, cookiesA, map[string]string{"X-Business-ID": bizA, "Idempotency-Key": uuid.NewString()}).Code)

	require.NoError(t, db.QueryRow(`SELECT quantity FROM inventories WHERE store_id = ? AND product_id = ?`, branchID, prodID).Scan(&branchQty))
	assert.Equal(t, "18.000", branchQty)

	// 5. Reports per store vs All stores
	recRepBranch := doJSONReq(t, router, http.MethodGet, "/api/v1/reports/sales?period=today&store_id="+branchID, nil, cookiesA, headersA)
	require.Equal(t, http.StatusOK, recRepBranch.Code)
	var repBranch struct {
		Data struct {
			NetSales int64 `json:"net_sales"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recRepBranch.Body.Bytes(), &repBranch))
	assert.Equal(t, int64(20000), repBranch.Data.NetSales)

	recRepMain := doJSONReq(t, router, http.MethodGet, "/api/v1/reports/sales?period=today&store_id="+mainStoreID, nil, cookiesA, headersA)
	require.Equal(t, http.StatusOK, recRepMain.Code)
	var repMain struct {
		Data struct {
			NetSales int64 `json:"net_sales"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recRepMain.Body.Bytes(), &repMain))
	assert.Equal(t, int64(0), repMain.Data.NetSales)

	// 6. Cashier Store Access Isolation: Cashier assigned to Main Store cannot checkout on Branch Store (403)
	cashierEmail := fmt.Sprintf("p9cashier_%d@example.com", time.Now().UnixNano())
	require.Equal(t, http.StatusCreated, doJSONReq(t, router, http.MethodPost, "/api/v1/businesses/"+bizA+"/members", map[string]any{
		"name": "Cashier P9", "email": cashierEmail, "temporary_password": "TempPassword123!",
	}, cookiesA, headersA).Code)
	recLoginC := doJSONReq(t, router, http.MethodPost, "/api/v1/auth/login", map[string]any{
		"email": cashierEmail, "password": "TempPassword123!",
	}, nil, nil)
	cashierCookies := recLoginC.Result().Cookies()
	require.Equal(t, http.StatusOK, doJSONReq(t, router, http.MethodPost, "/api/v1/auth/change-password", map[string]any{
		"old_password": "TempPassword123!", "new_password": "NewPassword123!", "new_password_confirmation": "NewPassword123!",
	}, cashierCookies, nil).Code)

	// Cashier denied on Branch Store
	assert.Equal(t, http.StatusForbidden, doJSONReq(t, router, http.MethodPost, "/api/v1/pos/checkout", map[string]any{
		"store_id":       branchID,
		"discount_type":  "NONE",
		"discount_value": "0",
		"items":          []map[string]any{{"product_id": prodID, "quantity": "1.000"}},
		"payments":       []map[string]any{{"payment_method_id": cashID, "amount": 10000, "cash_received": 10000}},
	}, cashierCookies, map[string]string{"X-Business-ID": bizA, "Idempotency-Key": uuid.NewString()}).Code)

	// Cashier cannot manage stores or transfers
	assert.Equal(t, http.StatusForbidden, doJSONReq(t, router, http.MethodPost, "/api/v1/stores", map[string]any{"name": "Illegal", "code": "ILL"}, cashierCookies, headersA).Code)
	assert.Equal(t, http.StatusForbidden, doJSONReq(t, router, http.MethodGet, "/api/v1/stock-transfers", nil, cashierCookies, headersA).Code)

	// Cross-business store access denied
	assert.Equal(t, http.StatusNotFound, doJSONReq(t, router, http.MethodGet, "/api/v1/stores/"+branchID, nil, cookiesB, headersB).Code)
}
