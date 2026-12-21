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

func TestPhase8_Purchase_GoodsReceipt_Payment_RBAC_TenantIsolation(t *testing.T) {
	router, db, cleanup := setupPhase2TestServer(t)
	defer cleanup()

	bizA, cookiesA := registerTestOwner(t, router, "p8a")
	bizB, cookiesB := registerTestOwner(t, router, "p8b")
	headersA := map[string]string{"X-Business-ID": bizA}
	headersB := map[string]string{"X-Business-ID": bizB}

	// Setup supplier & product in Business A, plus inactive supplier & product
	recSup := doJSONReq(t, router, http.MethodPost, "/api/v1/suppliers", map[string]any{
		"name": "PT Kopi Pemasok P8", "phone": "081111222333",
	}, cookiesA, headersA)
	require.Equal(t, http.StatusCreated, recSup.Code)
	var supResp struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recSup.Body.Bytes(), &supResp))

	recSupInactive := doJSONReq(t, router, http.MethodPost, "/api/v1/suppliers", map[string]any{
		"name": "Supplier Nonaktif",
	}, cookiesA, headersA)
	require.Equal(t, http.StatusCreated, recSupInactive.Code)
	var supInactiveResp struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recSupInactive.Body.Bytes(), &supInactiveResp))
	require.Equal(t, http.StatusOK, doJSONReq(t, router, http.MethodPatch, "/api/v1/suppliers/"+supInactiveResp.Data.ID+"/status", map[string]any{
		"is_active": false,
	}, cookiesA, headersA).Code)

	prodID := createTestProduct(t, router, bizA, cookiesA, "Biji Kopi P8", "5.000")
	todayStr := time.Now().UTC().Add(7 * time.Hour).Format("2006-01-02")

	// Inactive supplier rejected
	require.Equal(t, http.StatusUnprocessableEntity, doJSONReq(t, router, http.MethodPost, "/api/v1/purchases", map[string]any{
		"supplier_id":   supInactiveResp.Data.ID,
		"purchase_date": todayStr,
		"items":         []map[string]any{{"product_id": prodID, "quantity": "10.000", "unit_cost": 50000}},
	}, cookiesA, headersA).Code)

	// 1. Create Purchase (10 units @ Rp 50.000 = Rp 500.000) -> DRAFT, UNPAID
	recPur := doJSONReq(t, router, http.MethodPost, "/api/v1/purchases", map[string]any{
		"supplier_id":   supResp.Data.ID,
		"purchase_date": todayStr,
		"notes":         "Pembelian batch 1",
		"items":         []map[string]any{{"product_id": prodID, "quantity": "10.000", "unit_cost": 50000}},
	}, cookiesA, headersA)
	require.Equal(t, http.StatusCreated, recPur.Code, recPur.Body.String())
	var purResp struct {
		Data struct {
			ID             string `json:"id"`
			PurchaseNumber string `json:"purchase_number"`
			Status         string `json:"status"`
			PaymentStatus  string `json:"payment_status"`
			GrandTotal     int64  `json:"grand_total"`
			Items          []struct {
				ID string `json:"id"`
			} `json:"items"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recPur.Body.Bytes(), &purResp))
	assert.Regexp(t, `^PUR-\d{8}-0001$`, purResp.Data.PurchaseNumber)
	assert.Equal(t, "DRAFT", purResp.Data.Status)
	assert.Equal(t, "UNPAID", purResp.Data.PaymentStatus)
	assert.Equal(t, int64(500000), purResp.Data.GrandTotal)
	require.Len(t, purResp.Data.Items, 1)
	purItemID := purResp.Data.Items[0].ID

	// Stock must STILL be 0.000 before Goods Receipt
	var qtyBefore string
	require.NoError(t, db.QueryRow(`SELECT quantity FROM inventories WHERE business_id = ? AND product_id = ?`, bizA, prodID).Scan(&qtyBefore))
	assert.Equal(t, "0.000", qtyBefore)

	// 2. Partial Goods Receipt (4.000 of 10.000) -> PARTIALLY_RECEIVED, stock = 4.000
	recRcv1 := doJSONReq(t, router, http.MethodPost, "/api/v1/purchases/"+purResp.Data.ID+"/receive", map[string]any{
		"notes": "Pengiriman tahap 1",
		"items": []map[string]any{{"purchase_item_id": purItemID, "quantity_received": "4.000"}},
	}, cookiesA, headersA)
	require.Equal(t, http.StatusOK, recRcv1.Code, recRcv1.Body.String())
	var rcv1Resp struct {
		Data struct {
			Status string `json:"status"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recRcv1.Body.Bytes(), &rcv1Resp))
	assert.Equal(t, "PARTIALLY_RECEIVED", rcv1Resp.Data.Status)

	var qtyAfter1 string
	require.NoError(t, db.QueryRow(`SELECT quantity FROM inventories WHERE business_id = ? AND product_id = ?`, bizA, prodID).Scan(&qtyAfter1))
	assert.Equal(t, "4.000", qtyAfter1)

	// Over-receipt (7.000 > remaining 6.000) rejected
	require.Equal(t, http.StatusUnprocessableEntity, doJSONReq(t, router, http.MethodPost, "/api/v1/purchases/"+purResp.Data.ID+"/receive", map[string]any{
		"items": []map[string]any{{"purchase_item_id": purItemID, "quantity_received": "7.000"}},
	}, cookiesA, headersA).Code)

	// Remaining Goods Receipt (6.000) -> RECEIVED, stock = 10.000
	recRcv2 := doJSONReq(t, router, http.MethodPost, "/api/v1/purchases/"+purResp.Data.ID+"/receive", map[string]any{
		"notes": "Pelunasan barang",
		"items": []map[string]any{{"purchase_item_id": purItemID, "quantity_received": "6.000"}},
	}, cookiesA, headersA)
	require.Equal(t, http.StatusOK, recRcv2.Code)
	var rcv2Resp struct {
		Data struct {
			Status string `json:"status"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recRcv2.Body.Bytes(), &rcv2Resp))
	assert.Equal(t, "RECEIVED", rcv2Resp.Data.Status)

	var qtyAfter2 string
	require.NoError(t, db.QueryRow(`SELECT quantity FROM inventories WHERE business_id = ? AND product_id = ?`, bizA, prodID).Scan(&qtyAfter2))
	assert.Equal(t, "10.000", qtyAfter2)

	// Second receipt on already RECEIVED purchase rejected
	require.Equal(t, http.StatusUnprocessableEntity, doJSONReq(t, router, http.MethodPost, "/api/v1/purchases/"+purResp.Data.ID+"/receive", map[string]any{
		"items": []map[string]any{{"purchase_item_id": purItemID, "quantity_received": "1.000"}},
	}, cookiesA, headersA).Code)

	// 3. Partial & Full Payment (200.000 -> PARTIALLY_PAID, 300.000 -> PAID)
	recPay1 := doJSONReq(t, router, http.MethodPost, "/api/v1/purchases/"+purResp.Data.ID+"/payments", map[string]any{
		"payment_date":   todayStr,
		"amount":         200000,
		"payment_method": "BANK_TRANSFER",
	}, cookiesA, headersA)
	require.Equal(t, http.StatusCreated, recPay1.Code)
	var pay1Resp struct {
		Data struct {
			PaymentStatus string `json:"payment_status"`
			PaidAmount    int64  `json:"paid_amount"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recPay1.Body.Bytes(), &pay1Resp))
	assert.Equal(t, "PARTIALLY_PAID", pay1Resp.Data.PaymentStatus)
	assert.Equal(t, int64(200000), pay1Resp.Data.PaidAmount)

	// Overpayment rejected
	require.Equal(t, http.StatusUnprocessableEntity, doJSONReq(t, router, http.MethodPost, "/api/v1/purchases/"+purResp.Data.ID+"/payments", map[string]any{
		"payment_date":   todayStr,
		"amount":         300001,
		"payment_method": "CASH",
	}, cookiesA, headersA).Code)

	// Final payment -> PAID
	recPay2 := doJSONReq(t, router, http.MethodPost, "/api/v1/purchases/"+purResp.Data.ID+"/payments", map[string]any{
		"payment_date":   todayStr,
		"amount":         300000,
		"payment_method": "CASH",
	}, cookiesA, headersA)
	require.Equal(t, http.StatusCreated, recPay2.Code)
	var pay2Resp struct {
		Data struct {
			PaymentStatus string `json:"payment_status"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recPay2.Body.Bytes(), &pay2Resp))
	assert.Equal(t, "PAID", pay2Resp.Data.PaymentStatus)

	// Verify NO auto-expense was created (no double counting in financial overview)
	recOv := doJSONReq(t, router, http.MethodGet, "/api/v1/finance/overview?period=today", nil, cookiesA, headersA)
	require.Equal(t, http.StatusOK, recOv.Code)
	var ovResp struct {
		Data struct {
			TotalExpenses int64 `json:"total_expenses"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recOv.Body.Bytes(), &ovResp))
	assert.Equal(t, int64(0), ovResp.Data.TotalExpenses)

	// Verify Supplier purchases endpoint
	require.Equal(t, http.StatusOK, doJSONReq(t, router, http.MethodGet, "/api/v1/suppliers/"+supResp.Data.ID+"/purchases", nil, cookiesA, headersA).Code)

	// 4. Tenant Isolation & Cashier RBAC
	require.Equal(t, http.StatusNotFound, doJSONReq(t, router, http.MethodGet, "/api/v1/purchases/"+purResp.Data.ID, nil, cookiesB, headersB).Code)

	cashierEmail := fmt.Sprintf("p8cashier_%d@example.com", time.Now().UnixNano())
	require.Equal(t, http.StatusCreated, doJSONReq(t, router, http.MethodPost, "/api/v1/businesses/"+bizA+"/members", map[string]any{
		"name": "Cashier P8", "email": cashierEmail, "temporary_password": "TempPassword123!",
	}, cookiesA, headersA).Code)
	recLoginC := doJSONReq(t, router, http.MethodPost, "/api/v1/auth/login", map[string]any{
		"email": cashierEmail, "password": "TempPassword123!",
	}, nil, nil)
	cashierCookies := recLoginC.Result().Cookies()
	require.Equal(t, http.StatusOK, doJSONReq(t, router, http.MethodPost, "/api/v1/auth/change-password", map[string]any{
		"old_password": "TempPassword123!", "new_password": "NewPassword123!", "new_password_confirmation": "NewPassword123!",
	}, cashierCookies, nil).Code)

	assert.Equal(t, http.StatusForbidden, doJSONReq(t, router, http.MethodGet, "/api/v1/purchases", nil, cashierCookies, headersA).Code)
	assert.Equal(t, http.StatusForbidden, doJSONReq(t, router, http.MethodPost, "/api/v1/purchases", map[string]any{}, cashierCookies, headersA).Code)
}
