//go:build integration

package tests

import (
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPhase5_POS_Checkout_SplitPayment_Idempotency_Concurrency_Void(t *testing.T) {
	router, db, cleanup := setupPhase2TestServer(t)
	defer cleanup()

	bizA, cookiesA := registerTestOwner(t, router, "p5a")
	bizB, _ := registerTestOwner(t, router, "p5b")

	// Set 10% tax on Business A
	require.Equal(t, http.StatusOK, doJSONReq(t, router, http.MethodPatch, "/api/v1/businesses/"+bizA, map[string]any{
		"name": "Bisnis P5", "category": "Retail", "tax_percentage": "10.00",
	}, cookiesA, map[string]string{"X-Business-ID": bizA}).Code)

	prod1 := createTestProduct(t, router, bizA, cookiesA, "Kopi P5", "2.000")
	prod2 := createTestProduct(t, router, bizA, cookiesA, "Roti P5", "2.000")
	prodInactive := createTestProduct(t, router, bizA, cookiesA, "Nonaktif P5", "0")
	require.Equal(t, http.StatusOK, doJSONReq(t, router, http.MethodDelete, "/api/v1/products/"+prodInactive, nil, cookiesA, map[string]string{"X-Business-ID": bizA}).Code)

	// Stock In prod1 = 10.000, prod2 = 5.000
	require.Equal(t, http.StatusOK, doJSONReq(t, router, http.MethodPost, "/api/v1/inventory/stock-in", map[string]any{
		"product_id": prod1, "quantity": "10.000", "notes": "Init",
	}, cookiesA, map[string]string{"X-Business-ID": bizA}).Code)
	require.Equal(t, http.StatusOK, doJSONReq(t, router, http.MethodPost, "/api/v1/inventory/stock-in", map[string]any{
		"product_id": prod2, "quantity": "5.000", "notes": "Init",
	}, cookiesA, map[string]string{"X-Business-ID": bizA}).Code)

	// Get payment methods
	recPM := doJSONReq(t, router, http.MethodGet, "/api/v1/payment-methods", nil, cookiesA, map[string]string{"X-Business-ID": bizA})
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
	require.NotEmpty(t, pmMap["CASH"])
	require.NotEmpty(t, pmMap["QRIS"])

	// 1. Reject inactive product & insufficient stock
	assert.Equal(t, http.StatusUnprocessableEntity, doJSONReq(t, router, http.MethodPost, "/api/v1/pos/checkout", map[string]any{
		"discount_type": "NONE", "discount_value": "0",
		"items":    []map[string]any{{"product_id": prodInactive, "quantity": "1", "discount_amount": 0}},
		"payments": []map[string]any{{"payment_method_id": pmMap["CASH"], "amount": 10000, "cash_received": 10000}},
	}, cookiesA, map[string]string{"X-Business-ID": bizA, "Idempotency-Key": uuid.NewString()}).Code)

	assert.Equal(t, http.StatusUnprocessableEntity, doJSONReq(t, router, http.MethodPost, "/api/v1/pos/checkout", map[string]any{
		"discount_type": "NONE", "discount_value": "0",
		"items":    []map[string]any{{"product_id": prod2, "quantity": "99", "discount_amount": 0}},
		"payments": []map[string]any{{"payment_method_id": pmMap["CASH"], "amount": 990000, "cash_received": 990000}},
	}, cookiesA, map[string]string{"X-Business-ID": bizA, "Idempotency-Key": uuid.NewString()}).Code)

	// 2. Split Payment Checkout with Fixed Discount (10,000) & 10% Tax
	// prod1: 2 * 10000 = 20000; prod2: 1 * 10000 = 10000 => subtotal = 30000
	// discount = 10000 => taxable = 20000 => tax 10% = 2000 => grand_total = 22000
	// split payment: CASH 10000 (received 15000, change 5000) + QRIS 12000
	idemKey := uuid.NewString()
	checkoutPayload := map[string]any{
		"discount_type":  "FIXED",
		"discount_value": "10000",
		"notes":          "Split test",
		"items": []map[string]any{
			{"product_id": prod1, "quantity": "2.000", "discount_amount": 0},
			{"product_id": prod2, "quantity": "1.000", "discount_amount": 0},
		},
		"payments": []map[string]any{
			{"payment_method_id": pmMap["CASH"], "amount": 10000, "cash_received": 15000},
			{"payment_method_id": pmMap["QRIS"], "amount": 12000, "reference_number": "QR-999"},
		},
	}

	recCheckout := doJSONReq(t, router, http.MethodPost, "/api/v1/pos/checkout", checkoutPayload, cookiesA, map[string]string{
		"X-Business-ID": bizA, "Idempotency-Key": idemKey,
	})
	require.Equal(t, http.StatusCreated, recCheckout.Code, recCheckout.Body.String())

	var saleResp struct {
		Data struct {
			ID                string `json:"id"`
			TransactionNumber string `json:"transaction_number"`
			Subtotal          int64  `json:"subtotal"`
			DiscountAmount    int64  `json:"discount_amount"`
			TaxAmount         int64  `json:"tax_amount"`
			GrandTotal        int64  `json:"grand_total"`
			TotalChange       int64  `json:"total_change"`
			Items             []struct {
				ID        string `json:"id"`
				ProductID string `json:"product_id"`
			} `json:"items"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recCheckout.Body.Bytes(), &saleResp))
	assert.Regexp(t, regexp.MustCompile(`^TRX-\d{8}-0001$`), saleResp.Data.TransactionNumber)
	assert.Equal(t, int64(30000), saleResp.Data.Subtotal)
	assert.Equal(t, int64(10000), saleResp.Data.DiscountAmount)
	assert.Equal(t, int64(2000), saleResp.Data.TaxAmount)
	assert.Equal(t, int64(22000), saleResp.Data.GrandTotal)
	assert.Equal(t, int64(5000), saleResp.Data.TotalChange)

	// 3. Idempotency Replay (same key + same payload -> 200 OK, no second sale)
	recReplay := doJSONReq(t, router, http.MethodPost, "/api/v1/pos/checkout", checkoutPayload, cookiesA, map[string]string{
		"X-Business-ID": bizA, "Idempotency-Key": idemKey,
	})
	assert.Equal(t, http.StatusOK, recReplay.Code)

	// Idempotency Conflict (same key + different payload -> 409)
	recConflict := doJSONReq(t, router, http.MethodPost, "/api/v1/pos/checkout", map[string]any{
		"discount_type": "NONE", "discount_value": "0",
		"items":    []map[string]any{{"product_id": prod1, "quantity": "1", "discount_amount": 0}},
		"payments": []map[string]any{{"payment_method_id": pmMap["CASH"], "amount": 11000, "cash_received": 11000}},
	}, cookiesA, map[string]string{"X-Business-ID": bizA, "Idempotency-Key": idemKey})
	assert.Equal(t, http.StatusConflict, recConflict.Code)

	// Verify stock reduced: prod1 = 8.000, prod2 = 4.000
	var qty1, qty2 string
	require.NoError(t, db.QueryRow("SELECT quantity FROM inventories WHERE business_id = ? AND product_id = ?", bizA, prod1).Scan(&qty1))
	require.NoError(t, db.QueryRow("SELECT quantity FROM inventories WHERE business_id = ? AND product_id = ?", bizA, prod2).Scan(&qty2))
	assert.Equal(t, "8.000", qty1)
	assert.Equal(t, "4.000", qty2)

	// 4. Snapshot check: update prod1 price, old sale keeps 10000
	require.Equal(t, http.StatusOK, doJSONReq(t, router, http.MethodPatch, "/api/v1/products/"+prod1, map[string]any{
		"name": "Kopi P5 Baru", "purchase_price": 6000, "selling_price": 25000, "unit": "pcs", "status": "ACTIVE",
	}, cookiesA, map[string]string{"X-Business-ID": bizA}).Code)

	recDetail := doJSONReq(t, router, http.MethodGet, "/api/v1/transactions/"+saleResp.Data.ID, nil, cookiesA, map[string]string{"X-Business-ID": bizA})
	require.Equal(t, http.StatusOK, recDetail.Code)
	assert.Contains(t, recDetail.Body.String(), `"selling_price_snapshot":10000`)

	// 5. Void with Per-Item Restock (restock prod1=true, prod2=false)
	var item1ID, item2ID string
	for _, it := range saleResp.Data.Items {
		if it.ProductID == prod1 {
			item1ID = it.ID
		} else {
			item2ID = it.ID
		}
	}

	recVoid := doJSONReq(t, router, http.MethodPost, "/api/v1/transactions/"+saleResp.Data.ID+"/void", map[string]any{
		"reason": "Salah pesanan",
		"items": []map[string]any{
			{"sale_item_id": item1ID, "restock": true},
			{"sale_item_id": item2ID, "restock": false},
		},
	}, cookiesA, map[string]string{"X-Business-ID": bizA})
	require.Equal(t, http.StatusOK, recVoid.Code, recVoid.Body.String())
	assert.Contains(t, recVoid.Body.String(), `"status":"VOIDED"`)

	// Verify prod1 restored to 10.000, prod2 stays 4.000
	require.NoError(t, db.QueryRow("SELECT quantity FROM inventories WHERE business_id = ? AND product_id = ?", bizA, prod1).Scan(&qty1))
	require.NoError(t, db.QueryRow("SELECT quantity FROM inventories WHERE business_id = ? AND product_id = ?", bizA, prod2).Scan(&qty2))
	assert.Equal(t, "10.000", qty1)
	assert.Equal(t, "4.000", qty2)

	// Second void rejected
	assert.Equal(t, http.StatusUnprocessableEntity, doJSONReq(t, router, http.MethodPost, "/api/v1/transactions/"+saleResp.Data.ID+"/void", map[string]any{
		"reason": "Void lagi",
	}, cookiesA, map[string]string{"X-Business-ID": bizA}).Code)

	// 6. Concurrent Checkout on Last Stock (prod2 has 4.000; 2 concurrent checkouts each buying 3.000)
	var wg sync.WaitGroup
	codes := make([]int, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			// prod2 selling_price = 10000, qty 3 -> sub 30000, tax 10% -> grand 33000
			rec := doJSONReq(t, router, http.MethodPost, "/api/v1/pos/checkout", map[string]any{
				"discount_type": "NONE", "discount_value": "0",
				"items":    []map[string]any{{"product_id": prod2, "quantity": "3.000", "discount_amount": 0}},
				"payments": []map[string]any{{"payment_method_id": pmMap["CASH"], "amount": 33000, "cash_received": 33000}},
			}, cookiesA, map[string]string{"X-Business-ID": bizA, "Idempotency-Key": uuid.NewString()})
			codes[idx] = rec.Code
		}(i)
	}
	wg.Wait()
	assert.ElementsMatch(t, []int{http.StatusCreated, http.StatusUnprocessableEntity}, codes)

	require.NoError(t, db.QueryRow("SELECT quantity FROM inventories WHERE business_id = ? AND product_id = ?", bizA, prod2).Scan(&qty2))
	assert.Equal(t, "1.000", qty2)

	// 7. Tenant Isolation & Cashier RBAC
	assert.Equal(t, http.StatusForbidden, doJSONReq(t, router, http.MethodGet, "/api/v1/transactions/"+saleResp.Data.ID, nil, cookiesA, map[string]string{"X-Business-ID": bizB}).Code)

	cashierEmail := fmt.Sprintf("p5cashier_%d@example.com", time.Now().UnixNano())
	require.Equal(t, http.StatusCreated, doJSONReq(t, router, http.MethodPost, "/api/v1/businesses/"+bizA+"/members", map[string]any{
		"name": "Cashier P5", "email": cashierEmail, "temporary_password": "TempPassword123!",
	}, cookiesA, map[string]string{"X-Business-ID": bizA}).Code)
	recLoginC := doJSONReq(t, router, http.MethodPost, "/api/v1/auth/login", map[string]any{
		"email": cashierEmail, "password": "TempPassword123!",
	}, nil, nil)
	cookiesC := recLoginC.Result().Cookies()
	require.Equal(t, http.StatusOK, doJSONReq(t, router, http.MethodPost, "/api/v1/auth/change-password", map[string]any{
		"old_password": "TempPassword123!", "new_password": "NewPassword123!", "new_password_confirmation": "NewPassword123!",
	}, cookiesC, nil).Code)

	// Cashier cannot view Owner's transaction or void
	assert.Equal(t, http.StatusForbidden, doJSONReq(t, router, http.MethodGet, "/api/v1/transactions/"+saleResp.Data.ID, nil, cookiesC, map[string]string{"X-Business-ID": bizA}).Code)
	assert.Equal(t, http.StatusForbidden, doJSONReq(t, router, http.MethodPost, "/api/v1/transactions/"+saleResp.Data.ID+"/void", map[string]any{
		"reason": "Illegal",
	}, cookiesC, map[string]string{"X-Business-ID": bizA}).Code)
}
