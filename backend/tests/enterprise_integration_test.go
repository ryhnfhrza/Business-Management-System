//go:build integration

package tests

import (
	"bytes"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEnterprise_Accounts_Budgets_Shifts_Promos_Loyalty_Batches_Uploads(t *testing.T) {
	router, _, cleanup := setupPhase2TestServer(t)
	defer cleanup()

	bizA, cookiesA := registerTestOwner(t, router, "enta")
	bizB, cookiesB := registerTestOwner(t, router, "entb")
	headersA := map[string]string{"X-Business-ID": bizA}
	headersB := map[string]string{"X-Business-ID": bizB}

	// Get Store A and Store B
	recStoresA := doJSONReq(t, router, http.MethodGet, "/api/v1/stores", nil, cookiesA, headersA)
	require.Equal(t, http.StatusOK, recStoresA.Code)
	var storesAResp struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recStoresA.Body.Bytes(), &storesAResp))
	storeA := storesAResp.Data[0].ID

	recStoresB := doJSONReq(t, router, http.MethodGet, "/api/v1/stores", nil, cookiesB, headersB)
	require.Equal(t, http.StatusOK, recStoresB.Code)
	var storesBResp struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recStoresB.Body.Bytes(), &storesBResp))
	storeB := storesBResp.Data[0].ID

	// 1. Cash Accounts + Cross-tenant store_id rejection (HIGH-02)
	assert.Equal(t, http.StatusNotFound, doJSONReq(t, router, http.MethodPost, "/api/v1/cash-accounts", map[string]any{
		"store_id": storeB, "name": "Cross Tenant", "account_type": "CASH", "opening_balance": 1000,
	}, cookiesA, headersA).Code)

	recAcct1 := doJSONReq(t, router, http.MethodPost, "/api/v1/cash-accounts", map[string]any{
		"store_id": storeA, "name": "Kas Laci A", "account_type": "CASH", "opening_balance": 500000,
	}, cookiesA, headersA)
	require.Equal(t, http.StatusCreated, recAcct1.Code)
	var acct1Resp struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recAcct1.Body.Bytes(), &acct1Resp))

	recAcct2 := doJSONReq(t, router, http.MethodPost, "/api/v1/cash-accounts", map[string]any{
		"name": "Bank BCA A", "account_type": "BANK", "opening_balance": 1000000,
	}, cookiesA, headersA)
	require.Equal(t, http.StatusCreated, recAcct2.Code)
	var acct2Resp struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recAcct2.Body.Bytes(), &acct2Resp))

	recTrfAcct := doJSONReq(t, router, http.MethodPost, "/api/v1/cash-accounts/transfer", map[string]any{
		"from_account_id": acct2Resp.Data.ID, "to_account_id": acct1Resp.Data.ID, "amount": 200000, "notes": "Modal",
	}, cookiesA, headersA)
	require.Equal(t, http.StatusOK, recTrfAcct.Code, recTrfAcct.Body.String())

	// 2. Store Budgets + Cross-tenant store_id rejection (HIGH-02)
	monthStr := time.Now().UTC().Add(7 * time.Hour).Format("2006-01")
	assert.Equal(t, http.StatusNotFound, doJSONReq(t, router, http.MethodPut, "/api/v1/budgets", map[string]any{
		"store_id": storeB, "budget_month": monthStr, "revenue_target": 10000000, "expense_budget": 4000000,
	}, cookiesA, headersA).Code)
	require.Equal(t, http.StatusOK, doJSONReq(t, router, http.MethodPut, "/api/v1/budgets", map[string]any{
		"store_id": storeA, "budget_month": monthStr, "revenue_target": 10000000, "expense_budget": 4000000,
	}, cookiesA, headersA).Code)

	// 3. Open Shift + Promo Day Check (MED-01) + Loyalty Points Earn & Void Reversal (MED-02)
	recShift := doJSONReq(t, router, http.MethodPost, "/api/v1/shifts/open", map[string]any{
		"store_id": storeA, "opening_cash": 100000,
	}, cookiesA, headersA)
	require.Equal(t, http.StatusCreated, recShift.Code)
	var shiftResp struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recShift.Body.Bytes(), &shiftResp))

	prodID := createTestProduct(t, router, bizA, cookiesA, "Kopi Ent", "5.000")
	require.Equal(t, http.StatusOK, doJSONReq(t, router, http.MethodPost, "/api/v1/inventory/stock-in", map[string]any{
		"store_id": storeA, "product_id": prodID, "quantity": "20.000", "notes": "Init",
	}, cookiesA, headersA).Code)

	// Cross-tenant product batch rejected (HIGH-02)
	todayStr := time.Now().UTC().Add(7 * time.Hour).Format("2006-01-02")
	assert.Equal(t, http.StatusNotFound, doJSONReq(t, router, http.MethodPost, "/api/v1/inventory/batches", map[string]any{
		"store_id": storeB, "product_id": prodID, "batch_number": "B-ILLEGAL", "expiry_date": todayStr, "quantity": "1.000",
	}, cookiesB, headersB).Code)

	require.Equal(t, http.StatusCreated, doJSONReq(t, router, http.MethodPost, "/api/v1/inventory/batches", map[string]any{
		"store_id": storeA, "product_id": prodID, "batch_number": "B-ENT-01", "expiry_date": todayStr, "quantity": "5.000",
	}, cookiesA, headersA).Code)

	// Create promo valid ONLY on a different weekday -> must fail in Checkout (MED-01)
	todayWIB := time.Now().UTC().Add(7 * time.Hour)
	otherDay := fmt.Sprintf("%d", (int(todayWIB.Weekday())+1)%7)
	require.Equal(t, http.StatusCreated, doJSONReq(t, router, http.MethodPost, "/api/v1/promotions", map[string]any{
		"code": "OTHERDAY", "name": "Other Day Promo", "promo_type": "FIXED", "discount_value": 5000,
		"min_purchase": 0, "applicable_days": otherDay, "start_date": todayStr, "end_date": todayStr,
	}, cookiesA, headersA).Code)

	// Create valid promo for today
	require.Equal(t, http.StatusCreated, doJSONReq(t, router, http.MethodPost, "/api/v1/promotions", map[string]any{
		"code": "TODAY5K", "name": "Today 5K", "promo_type": "FIXED", "discount_value": 5000,
		"min_purchase": 10000, "start_date": todayStr, "end_date": todayStr,
	}, cookiesA, headersA).Code)

	// Create customer
	recCust := doJSONReq(t, router, http.MethodPost, "/api/v1/customers", map[string]any{
		"name": "Member Loyalty", "phone": "081999888777",
	}, cookiesA, headersA)
	require.Equal(t, http.StatusCreated, recCust.Code)
	var custResp struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recCust.Body.Bytes(), &custResp))

	// Get CASH payment method
	recPM := doJSONReq(t, router, http.MethodGet, "/api/v1/payment-methods", nil, cookiesA, headersA)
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

	// Checkout with OTHERDAY promo -> 422 PROMO_DAY_MISMATCH
	assert.Equal(t, http.StatusUnprocessableEntity, doJSONReq(t, router, http.MethodPost, "/api/v1/pos/checkout", map[string]any{
		"store_id": storeA, "customer_id": custResp.Data.ID, "promo_code": "OTHERDAY",
		"discount_type": "NONE", "discount_value": "0",
		"items":    []map[string]any{{"product_id": prodID, "quantity": "2.000"}},
		"payments": []map[string]any{{"payment_method_id": cashID, "amount": 15000, "cash_received": 15000}},
	}, cookiesA, map[string]string{"X-Business-ID": bizA, "Idempotency-Key": uuid.NewString()}).Code)

	// Checkout with TODAY5K promo (2 x 10.000 - 5.000 = 15.000 -> earns 1 point)
	recSale := doJSONReq(t, router, http.MethodPost, "/api/v1/pos/checkout", map[string]any{
		"store_id": storeA, "customer_id": custResp.Data.ID, "promo_code": "TODAY5K",
		"discount_type": "NONE", "discount_value": "0",
		"items":    []map[string]any{{"product_id": prodID, "quantity": "2.000"}},
		"payments": []map[string]any{{"payment_method_id": cashID, "amount": 15000, "cash_received": 20000}},
	}, cookiesA, map[string]string{"X-Business-ID": bizA, "Idempotency-Key": uuid.NewString()})
	require.Equal(t, http.StatusCreated, recSale.Code, recSale.Body.String())
	var saleResp struct {
		Data struct {
			ID    string `json:"id"`
			Items []struct {
				ID string `json:"id"`
			} `json:"items"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recSale.Body.Bytes(), &saleResp))

	// Void sale -> must reverse loyalty points & promo used_count (MED-02)
	require.Equal(t, http.StatusOK, doJSONReq(t, router, http.MethodPost, "/api/v1/transactions/"+saleResp.Data.ID+"/void", map[string]any{
		"reason": "Test void reversal",
		"items":  []map[string]any{{"sale_item_id": saleResp.Data.Items[0].ID, "restock": true}},
	}, cookiesA, headersA).Code)

	recLoy := doJSONReq(t, router, http.MethodGet, "/api/v1/loyalty/members", nil, cookiesA, headersA)
	require.Equal(t, http.StatusOK, recLoy.Code)
	var loyResp struct {
		Data []struct {
			CustomerID    string `json:"customer_id"`
			LoyaltyPoints int    `json:"loyalty_points"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recLoy.Body.Bytes(), &loyResp))
	for _, m := range loyResp.Data {
		if m.CustomerID == custResp.Data.ID {
			assert.Equal(t, 0, m.LoyaltyPoints)
		}
	}

	// Close shift with deposit
	require.Equal(t, http.StatusOK, doJSONReq(t, router, http.MethodPost, "/api/v1/shifts/"+shiftResp.Data.ID+"/close", map[string]any{
		"actual_cash": 100000, "deposit_account_id": acct1Resp.Data.ID, "notes": "Tutup shift",
	}, cookiesA, headersA).Code)

	// 4. Receipt Upload + Authenticated/Tenant-Isolated Download (HIGH-01)
	var bodyBuf bytes.Buffer
	mw := multipart.NewWriter(&bodyBuf)
	part, err := mw.CreateFormFile("file", "nota.png")
	require.NoError(t, err)
	// Minimal valid PNG header + IHDR bytes so magic-byte MIME detection recognizes image/png
	_, _ = part.Write([]byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR\x00\x00\x00\x01\x00\x00\x00\x01\x08\x02\x00\x00\x00\x90wS\xde"))
	_ = mw.Close()

	upReq := httptest.NewRequest(http.MethodPost, "/api/v1/uploads/receipts", &bodyBuf)
	upReq.Header.Set("Content-Type", mw.FormDataContentType())
	upReq.Header.Set("X-Business-ID", bizA)
	for _, c := range cookiesA {
		upReq.AddCookie(c)
		if c.Name == "csrf_token" {
			upReq.Header.Set("X-CSRF-Token", c.Value)
		}
	}
	upRec := httptest.NewRecorder()
	router.ServeHTTP(upRec, upReq)
	require.Equal(t, http.StatusCreated, upRec.Code, upRec.Body.String())

	var upResp struct {
		Data struct {
			URL string `json:"url"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(upRec.Body.Bytes(), &upResp))
	assert.True(t, strings.HasPrefix(upResp.Data.URL, "/api/v1/uploads/receipts/"))

	// Owner A can download -> 200; Unauthenticated -> 401; Owner B -> 404
	assert.Equal(t, http.StatusOK, doJSONReq(t, router, http.MethodGet, upResp.Data.URL, nil, cookiesA, headersA).Code)
	assert.Equal(t, http.StatusUnauthorized, doJSONReq(t, router, http.MethodGet, upResp.Data.URL, nil, nil, nil).Code)
	assert.Equal(t, http.StatusNotFound, doJSONReq(t, router, http.MethodGet, upResp.Data.URL, nil, cookiesB, headersB).Code)

	_ = os.RemoveAll("uploads/receipts/" + bizA)
}
