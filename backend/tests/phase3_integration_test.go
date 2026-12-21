//go:build integration

package tests

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func registerTestOwner(t *testing.T, router http.Handler, prefix string) (string, []*http.Cookie) {
	t.Helper()
	suffix := fmt.Sprintf("%s_%d", prefix, time.Now().UnixNano())
	rec := doJSONReq(t, router, http.MethodPost, "/api/v1/auth/register", map[string]any{
		"name":                  "Owner " + suffix,
		"email":                 suffix + "@example.com",
		"password":              "Password123!",
		"password_confirmation": "Password123!",
		"business_name":         "Biz " + suffix,
		"business_category":     "Retail",
	}, nil, nil)
	require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())

	var resp struct {
		Data struct {
			ActiveBusinessID string `json:"active_business_id"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	return resp.Data.ActiveBusinessID, rec.Result().Cookies()
}

func TestPhase3_Category_Product_InventoryInit_TenantIsolation_RBAC(t *testing.T) {
	router, db, cleanup := setupPhase2TestServer(t)
	defer cleanup()

	bizA, cookiesA := registerTestOwner(t, router, "p3a")
	bizB, cookiesB := registerTestOwner(t, router, "p3b")

	// 1. Category CRUD + Validation
	recEmptyCat := doJSONReq(t, router, http.MethodPost, "/api/v1/categories", map[string]any{
		"name": "",
	}, cookiesA, map[string]string{"X-Business-ID": bizA})
	assert.Equal(t, http.StatusBadRequest, recEmptyCat.Code)

	recCatA := doJSONReq(t, router, http.MethodPost, "/api/v1/categories", map[string]any{
		"name":        "Minuman",
		"description": "Aneka minuman",
	}, cookiesA, map[string]string{"X-Business-ID": bizA})
	require.Equal(t, http.StatusCreated, recCatA.Code, recCatA.Body.String())

	var catResp struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recCatA.Body.Bytes(), &catResp))
	catAID := catResp.Data.ID

	// Duplicate category in same business rejected
	recDupCat := doJSONReq(t, router, http.MethodPost, "/api/v1/categories", map[string]any{
		"name": "Minuman",
	}, cookiesA, map[string]string{"X-Business-ID": bizA})
	assert.Equal(t, http.StatusConflict, recDupCat.Code)

	// Same category name allowed in Business B
	recCatB := doJSONReq(t, router, http.MethodPost, "/api/v1/categories", map[string]any{
		"name": "Minuman",
	}, cookiesB, map[string]string{"X-Business-ID": bizB})
	require.Equal(t, http.StatusCreated, recCatB.Code)
	var catBResp struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recCatB.Body.Bytes(), &catBResp))
	catBID := catBResp.Data.ID

	// Update category
	recUpdCat := doJSONReq(t, router, http.MethodPatch, "/api/v1/categories/"+catAID, map[string]any{
		"name":   "Minuman Dingin",
		"status": "ACTIVE",
	}, cookiesA, map[string]string{"X-Business-ID": bizA})
	assert.Equal(t, http.StatusOK, recUpdCat.Code)

	// 2. Product Validation & Creation + Atomic Inventory Init (quantity = 0)
	recNegPrice := doJSONReq(t, router, http.MethodPost, "/api/v1/products", map[string]any{
		"name":           "Es Kopi",
		"purchase_price": -500,
		"selling_price":  15000,
		"unit":           "cup",
	}, cookiesA, map[string]string{"X-Business-ID": bizA})
	assert.Equal(t, http.StatusBadRequest, recNegPrice.Code)

	// Cross-business category rejected
	recCrossCat := doJSONReq(t, router, http.MethodPost, "/api/v1/products", map[string]any{
		"name":           "Es Kopi",
		"category_id":    catBID,
		"purchase_price": 5000,
		"selling_price":  15000,
		"unit":           "cup",
	}, cookiesA, map[string]string{"X-Business-ID": bizA})
	assert.Equal(t, http.StatusBadRequest, recCrossCat.Code)

	// Valid product creation
	recProdA := doJSONReq(t, router, http.MethodPost, "/api/v1/products", map[string]any{
		"name":           "Kopi Susu",
		"category_id":    catAID,
		"sku":            "SKU-001",
		"barcode":        "BAR-001",
		"purchase_price": 8000,
		"selling_price":  18000,
		"unit":           "cup",
		"minimum_stock":  "5",
		"image_url":      "https://example.com/kopi.jpg",
	}, cookiesA, map[string]string{"X-Business-ID": bizA})
	require.Equal(t, http.StatusCreated, recProdA.Code, recProdA.Body.String())

	var prodResp struct {
		Data struct {
			ID            string `json:"id"`
			StockQuantity string `json:"stock_quantity"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recProdA.Body.Bytes(), &prodResp))
	prodAID := prodResp.Data.ID
	assert.Equal(t, "0.000", prodResp.Data.StockQuantity)

	// Verify inventory record created in DB with quantity 0.000 on primary store
	var invCount int
	var invQty string
	err := db.QueryRow(`
		SELECT COUNT(*), COALESCE(MAX(i.quantity), '0.000')
		FROM inventories i
		INNER JOIN stores s ON s.id = i.store_id
		WHERE i.business_id = ? AND i.product_id = ? AND s.is_primary = TRUE
	`, bizA, prodAID).Scan(&invCount, &invQty)
	require.NoError(t, err)
	assert.Equal(t, 1, invCount)
	assert.Equal(t, "0.000", invQty)

	// Duplicate SKU and Barcode in same business rejected
	recDupSKU := doJSONReq(t, router, http.MethodPost, "/api/v1/products", map[string]any{
		"name":           "Kopi Lain",
		"sku":            "SKU-001",
		"purchase_price": 5000,
		"selling_price":  10000,
		"unit":           "cup",
	}, cookiesA, map[string]string{"X-Business-ID": bizA})
	assert.Equal(t, http.StatusConflict, recDupSKU.Code)
	assert.Contains(t, recDupSKU.Body.String(), "DUPLICATE_SKU")

	recDupBarcode := doJSONReq(t, router, http.MethodPost, "/api/v1/products", map[string]any{
		"name":           "Kopi Lain",
		"barcode":        "BAR-001",
		"purchase_price": 5000,
		"selling_price":  10000,
		"unit":           "cup",
	}, cookiesA, map[string]string{"X-Business-ID": bizA})
	assert.Equal(t, http.StatusConflict, recDupBarcode.Code)
	assert.Contains(t, recDupBarcode.Body.String(), "DUPLICATE_BARCODE")

	// Same SKU allowed in Business B
	recProdB := doJSONReq(t, router, http.MethodPost, "/api/v1/products", map[string]any{
		"name":           "Teh Tarik B",
		"sku":            "SKU-001",
		"purchase_price": 4000,
		"selling_price":  12000,
		"unit":           "cup",
	}, cookiesB, map[string]string{"X-Business-ID": bizB})
	require.Equal(t, http.StatusCreated, recProdB.Code)
	var prodBResp struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recProdB.Body.Bytes(), &prodBResp))
	prodBID := prodBResp.Data.ID

	// 3. Atomic Rollback Verification: if primary store missing, product must be rolled back
	_, err = db.Exec("UPDATE stores SET is_primary = FALSE WHERE business_id = ?", bizB)
	require.NoError(t, err)

	recRollback := doJSONReq(t, router, http.MethodPost, "/api/v1/products", map[string]any{
		"name":           "Should Rollback",
		"purchase_price": 1000,
		"selling_price":  2000,
		"unit":           "pcs",
	}, cookiesB, map[string]string{"X-Business-ID": bizB})
	assert.Equal(t, http.StatusInternalServerError, recRollback.Code)

	var rolledBackCount int
	require.NoError(t, db.QueryRow("SELECT COUNT(*) FROM products WHERE business_id = ? AND name = 'Should Rollback'", bizB).Scan(&rolledBackCount))
	assert.Equal(t, 0, rolledBackCount)

	// Restore primary store for Business B
	_, err = db.Exec("UPDATE stores SET is_primary = TRUE WHERE business_id = ? AND code = 'MAIN'", bizB)
	require.NoError(t, err)

	// 4. Tenant Isolation Tests (Business A cannot access Business B products/categories)
	assert.Equal(t, http.StatusNotFound, doJSONReq(t, router, http.MethodGet, "/api/v1/products/"+prodBID, nil, cookiesA, map[string]string{"X-Business-ID": bizA}).Code)
	assert.Equal(t, http.StatusNotFound, doJSONReq(t, router, http.MethodPatch, "/api/v1/products/"+prodBID, map[string]any{
		"name": "Hacked", "purchase_price": 1, "selling_price": 2, "unit": "pcs", "status": "ACTIVE",
	}, cookiesA, map[string]string{"X-Business-ID": bizA}).Code)
	assert.Equal(t, http.StatusNotFound, doJSONReq(t, router, http.MethodDelete, "/api/v1/products/"+prodBID, nil, cookiesA, map[string]string{"X-Business-ID": bizA}).Code)
	assert.Equal(t, http.StatusForbidden, doJSONReq(t, router, http.MethodGet, "/api/v1/products/"+prodBID, nil, cookiesA, map[string]string{"X-Business-ID": bizB}).Code)

	// 5. Search, Filter, & Pagination
	recSearch := doJSONReq(t, router, http.MethodGet, "/api/v1/products?search=BAR-001", nil, cookiesA, map[string]string{"X-Business-ID": bizA})
	require.Equal(t, http.StatusOK, recSearch.Code)
	assert.Contains(t, recSearch.Body.String(), "Kopi Susu")
	assert.NotContains(t, recSearch.Body.String(), "Teh Tarik B")

	// 6. RBAC: Cashier can view, cannot create/update/delete
	cashierEmail := fmt.Sprintf("p3cashier_%d@example.com", time.Now().UnixNano())
	recCashier := doJSONReq(t, router, http.MethodPost, "/api/v1/businesses/"+bizA+"/members", map[string]any{
		"name":               "Cashier P3",
		"email":              cashierEmail,
		"temporary_password": "TempPassword123!",
	}, cookiesA, map[string]string{"X-Business-ID": bizA})
	require.Equal(t, http.StatusCreated, recCashier.Code)

	recLoginC := doJSONReq(t, router, http.MethodPost, "/api/v1/auth/login", map[string]any{
		"email":    cashierEmail,
		"password": "TempPassword123!",
	}, nil, nil)
	require.Equal(t, http.StatusOK, recLoginC.Code)
	cookiesC := recLoginC.Result().Cookies()

	require.Equal(t, http.StatusOK, doJSONReq(t, router, http.MethodPost, "/api/v1/auth/change-password", map[string]any{
		"old_password":              "TempPassword123!",
		"new_password":              "NewPassword123!",
		"new_password_confirmation": "NewPassword123!",
	}, cookiesC, nil).Code)

	assert.Equal(t, http.StatusOK, doJSONReq(t, router, http.MethodGet, "/api/v1/products", nil, cookiesC, map[string]string{"X-Business-ID": bizA}).Code)
	assert.Equal(t, http.StatusOK, doJSONReq(t, router, http.MethodGet, "/api/v1/categories", nil, cookiesC, map[string]string{"X-Business-ID": bizA}).Code)
	assert.Equal(t, http.StatusForbidden, doJSONReq(t, router, http.MethodPost, "/api/v1/products", map[string]any{
		"name": "Ilegal", "purchase_price": 100, "selling_price": 200, "unit": "pcs",
	}, cookiesC, map[string]string{"X-Business-ID": bizA}).Code)
	assert.Equal(t, http.StatusForbidden, doJSONReq(t, router, http.MethodPost, "/api/v1/categories", map[string]any{
		"name": "Ilegal Cat",
	}, cookiesC, map[string]string{"X-Business-ID": bizA}).Code)

	// 7. Deactivate Product & Category + Audit Log check
	assert.Equal(t, http.StatusOK, doJSONReq(t, router, http.MethodDelete, "/api/v1/products/"+prodAID, nil, cookiesA, map[string]string{"X-Business-ID": bizA}).Code)
	assert.Equal(t, http.StatusOK, doJSONReq(t, router, http.MethodDelete, "/api/v1/categories/"+catAID, nil, cookiesA, map[string]string{"X-Business-ID": bizA}).Code)

	var auditCount int
	require.NoError(t, db.QueryRow("SELECT COUNT(*) FROM audit_logs WHERE business_id = ? AND action IN ('CATEGORY_CREATED','PRODUCT_CREATED','PRODUCT_DEACTIVATED','CATEGORY_DEACTIVATED')", bizA).Scan(&auditCount))
	assert.GreaterOrEqual(t, auditCount, 4)
}
