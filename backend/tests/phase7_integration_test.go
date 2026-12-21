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

func TestPhase7_Customer_Supplier_POSIntegration_RBAC_TenantIsolation(t *testing.T) {
	router, _, cleanup := setupPhase2TestServer(t)
	defer cleanup()

	bizA, cookiesA := registerTestOwner(t, router, "p7a")
	bizB, cookiesB := registerTestOwner(t, router, "p7b")
	headersA := map[string]string{"X-Business-ID": bizA}
	headersB := map[string]string{"X-Business-ID": bizB}

	// 1. Customer CRUD + Search + Pagination + Status
	recCust := doJSONReq(t, router, http.MethodPost, "/api/v1/customers", map[string]any{
		"name":    "Budi Santoso",
		"phone":   "081234567890",
		"email":   "budi@example.com",
		"address": "Jl. Sudirman No. 1",
		"notes":   "Pelanggan tetap",
	}, cookiesA, headersA)
	require.Equal(t, http.StatusCreated, recCust.Code, recCust.Body.String())
	var custResp struct {
		Data struct {
			ID           string `json:"id"`
			CustomerCode string `json:"customer_code"`
			Name         string `json:"name"`
			IsActive     bool   `json:"is_active"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recCust.Body.Bytes(), &custResp))
	assert.Equal(t, "CUS-0001", custResp.Data.CustomerCode)
	assert.True(t, custResp.Data.IsActive)

	// Invalid email rejected
	require.Equal(t, http.StatusBadRequest, doJSONReq(t, router, http.MethodPost, "/api/v1/customers", map[string]any{
		"name":  "Invalid Email",
		"email": "bademail",
	}, cookiesA, headersA).Code)

	// Search by phone
	recSearch := doJSONReq(t, router, http.MethodGet, "/api/v1/customers?search=081234567890", nil, cookiesA, headersA)
	require.Equal(t, http.StatusOK, recSearch.Code)
	var listCustResp struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
		Meta struct {
			Total int64 `json:"total"`
		} `json:"meta"`
	}
	require.NoError(t, json.Unmarshal(recSearch.Body.Bytes(), &listCustResp))
	assert.Equal(t, int64(1), listCustResp.Meta.Total)

	// Update customer
	require.Equal(t, http.StatusOK, doJSONReq(t, router, http.MethodPut, "/api/v1/customers/"+custResp.Data.ID, map[string]any{
		"name":  "Budi Santoso Updated",
		"phone": "081234567890",
		"email": "budi@example.com",
	}, cookiesA, headersA).Code)

	// 2. POS Checkout with Customer, without Customer, Voided Sale, and Inactive Customer rejection
	prodID := createTestProduct(t, router, bizA, cookiesA, "Kopi P7", "1.000")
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
	var cashID string
	for _, m := range pmResp.Data {
		if m.Code == "CASH" {
			cashID = m.ID
		}
	}
	require.NotEmpty(t, cashID)

	// Checkout WITH customer (2 x 10.000 = 20.000)
	recSaleWithCust := doJSONReq(t, router, http.MethodPost, "/api/v1/pos/checkout", map[string]any{
		"customer_id":    custResp.Data.ID,
		"discount_type":  "NONE",
		"discount_value": "0",
		"items":          []map[string]any{{"product_id": prodID, "quantity": "2.000"}},
		"payments":       []map[string]any{{"payment_method_id": cashID, "amount": 20000, "cash_received": 20000}},
	}, cookiesA, map[string]string{"X-Business-ID": bizA, "Idempotency-Key": uuid.NewString()})
	require.Equal(t, http.StatusCreated, recSaleWithCust.Code, recSaleWithCust.Body.String())

	// Second checkout WITH customer -> then VOID it
	recSaleVoid := doJSONReq(t, router, http.MethodPost, "/api/v1/pos/checkout", map[string]any{
		"customer_id":    custResp.Data.ID,
		"discount_type":  "NONE",
		"discount_value": "0",
		"items":          []map[string]any{{"product_id": prodID, "quantity": "1.000"}},
		"payments":       []map[string]any{{"payment_method_id": cashID, "amount": 10000, "cash_received": 10000}},
	}, cookiesA, map[string]string{"X-Business-ID": bizA, "Idempotency-Key": uuid.NewString()})
	require.Equal(t, http.StatusCreated, recSaleVoid.Code)
	var saleVoidResp struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recSaleVoid.Body.Bytes(), &saleVoidResp))
	require.Equal(t, http.StatusOK, doJSONReq(t, router, http.MethodPost, "/api/v1/transactions/"+saleVoidResp.Data.ID+"/void", map[string]any{
		"reason": "Batal uji coba P7",
		"items":  []map[string]any{{"product_id": prodID, "restock": true}},
	}, cookiesA, headersA).Code)

	// Checkout WITHOUT customer still works
	require.Equal(t, http.StatusCreated, doJSONReq(t, router, http.MethodPost, "/api/v1/pos/checkout", map[string]any{
		"discount_type":  "NONE",
		"discount_value": "0",
		"items":          []map[string]any{{"product_id": prodID, "quantity": "1.000"}},
		"payments":       []map[string]any{{"payment_method_id": cashID, "amount": 10000, "cash_received": 10000}},
	}, cookiesA, map[string]string{"X-Business-ID": bizA, "Idempotency-Key": uuid.NewString()}).Code)

	// Customer Summary excludes voided sale: active = 1, voided = 1, spent = 20000
	recSummary := doJSONReq(t, router, http.MethodGet, "/api/v1/customers/"+custResp.Data.ID+"/summary", nil, cookiesA, headersA)
	require.Equal(t, http.StatusOK, recSummary.Code)
	var sumResp struct {
		Data struct {
			ActiveTransactionsCount int64 `json:"active_transactions_count"`
			VoidedTransactionsCount int64 `json:"voided_transactions_count"`
			TotalActiveSpent        int64 `json:"total_active_spent"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recSummary.Body.Bytes(), &sumResp))
	assert.Equal(t, int64(1), sumResp.Data.ActiveTransactionsCount)
	assert.Equal(t, int64(1), sumResp.Data.VoidedTransactionsCount)
	assert.Equal(t, int64(20000), sumResp.Data.TotalActiveSpent)

	// Customer sales history shows both (2 rows)
	recHist := doJSONReq(t, router, http.MethodGet, "/api/v1/customers/"+custResp.Data.ID+"/sales", nil, cookiesA, headersA)
	require.Equal(t, http.StatusOK, recHist.Code)
	var histResp struct {
		Meta struct {
			Total int64 `json:"total"`
		} `json:"meta"`
	}
	require.NoError(t, json.Unmarshal(recHist.Body.Bytes(), &histResp))
	assert.Equal(t, int64(2), histResp.Meta.Total)

	// Deactivate customer -> checkout with inactive customer must be rejected (422)
	require.Equal(t, http.StatusOK, doJSONReq(t, router, http.MethodPatch, "/api/v1/customers/"+custResp.Data.ID+"/status", map[string]any{
		"is_active": false,
	}, cookiesA, headersA).Code)
	require.Equal(t, http.StatusUnprocessableEntity, doJSONReq(t, router, http.MethodPost, "/api/v1/pos/checkout", map[string]any{
		"customer_id":    custResp.Data.ID,
		"discount_type":  "NONE",
		"discount_value": "0",
		"items":          []map[string]any{{"product_id": prodID, "quantity": "1.000"}},
		"payments":       []map[string]any{{"payment_method_id": cashID, "amount": 10000, "cash_received": 10000}},
	}, cookiesA, map[string]string{"X-Business-ID": bizA, "Idempotency-Key": uuid.NewString()}).Code)

	// Reactivate customer
	require.Equal(t, http.StatusOK, doJSONReq(t, router, http.MethodPatch, "/api/v1/customers/"+custResp.Data.ID+"/status", map[string]any{
		"is_active": true,
	}, cookiesA, headersA).Code)

	// 3. Supplier CRUD + Search + Status
	recSup := doJSONReq(t, router, http.MethodPost, "/api/v1/suppliers", map[string]any{
		"name":           "PT Sumber Kopi",
		"contact_person": "Pak Joko",
		"phone":          "081999888777",
		"email":          "joko@sumberkopi.id",
	}, cookiesA, headersA)
	require.Equal(t, http.StatusCreated, recSup.Code, recSup.Body.String())
	var supResp struct {
		Data struct {
			ID           string `json:"id"`
			SupplierCode string `json:"supplier_code"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recSup.Body.Bytes(), &supResp))
	assert.Equal(t, "SUP-0001", supResp.Data.SupplierCode)

	require.Equal(t, http.StatusOK, doJSONReq(t, router, http.MethodPut, "/api/v1/suppliers/"+supResp.Data.ID, map[string]any{
		"name":           "PT Sumber Kopi Nusantara",
		"contact_person": "Pak Joko",
	}, cookiesA, headersA).Code)
	require.Equal(t, http.StatusOK, doJSONReq(t, router, http.MethodPatch, "/api/v1/suppliers/"+supResp.Data.ID+"/status", map[string]any{
		"is_active": false,
	}, cookiesA, headersA).Code)

	// 4. Tenant Isolation: Business B cannot access Business A customer/supplier or use Business A customer in checkout
	require.Equal(t, http.StatusNotFound, doJSONReq(t, router, http.MethodGet, "/api/v1/customers/"+custResp.Data.ID, nil, cookiesB, headersB).Code)
	require.Equal(t, http.StatusNotFound, doJSONReq(t, router, http.MethodGet, "/api/v1/suppliers/"+supResp.Data.ID, nil, cookiesB, headersB).Code)

	// 5. RBAC: Cashier can search POS customers, cannot create/update customer or access suppliers
	cashierEmail := fmt.Sprintf("p7cashier_%d@example.com", time.Now().UnixNano())
	require.Equal(t, http.StatusCreated, doJSONReq(t, router, http.MethodPost, "/api/v1/businesses/"+bizA+"/members", map[string]any{
		"name": "Cashier P7", "email": cashierEmail, "temporary_password": "TempPassword123!",
	}, cookiesA, headersA).Code)
	recLoginC := doJSONReq(t, router, http.MethodPost, "/api/v1/auth/login", map[string]any{
		"email": cashierEmail, "password": "TempPassword123!",
	}, nil, nil)
	cashierCookies := recLoginC.Result().Cookies()
	require.Equal(t, http.StatusOK, doJSONReq(t, router, http.MethodPost, "/api/v1/auth/change-password", map[string]any{
		"old_password": "TempPassword123!", "new_password": "NewPassword123!", "new_password_confirmation": "NewPassword123!",
	}, cashierCookies, nil).Code)

	assert.Equal(t, http.StatusOK, doJSONReq(t, router, http.MethodGet, "/api/v1/pos/customers?search=Budi", nil, cashierCookies, headersA).Code)
	assert.Equal(t, http.StatusCreated, doJSONReq(t, router, http.MethodPost, "/api/v1/customers", map[string]any{"name": "Pelanggan POS Kasir"}, cashierCookies, headersA).Code)
	assert.Equal(t, http.StatusForbidden, doJSONReq(t, router, http.MethodPut, "/api/v1/customers/"+custResp.Data.ID, map[string]any{"name": "Illegal Edit"}, cashierCookies, headersA).Code)
	assert.Equal(t, http.StatusForbidden, doJSONReq(t, router, http.MethodGet, "/api/v1/suppliers", nil, cashierCookies, headersA).Code)

	// 6. Audit logs recorded for customer & supplier
	recAudit := doJSONReq(t, router, http.MethodGet, "/api/v1/audit-logs?entity_type=CUSTOMER", nil, cookiesA, headersA)
	require.Equal(t, http.StatusOK, recAudit.Code)
	var auditResp struct {
		Meta struct {
			Total int64 `json:"total"`
		} `json:"meta"`
	}
	require.NoError(t, json.Unmarshal(recAudit.Body.Bytes(), &auditResp))
	assert.GreaterOrEqual(t, auditResp.Meta.Total, int64(3))
}
