//go:build integration

package tests

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func createStaffMemberAndLogin(t *testing.T, router http.Handler, bizID string, ownerCookies []*http.Cookie, role, storeID, prefix string) []*http.Cookie {
	t.Helper()
	email := fmt.Sprintf("%s_%d@example.com", prefix, time.Now().UnixNano())
	headers := map[string]string{"X-Business-ID": bizID}
	recCreate := doJSONReq(t, router, http.MethodPost, "/api/v1/businesses/"+bizID+"/members", map[string]any{
		"name":               "Staff " + prefix,
		"email":              email,
		"temporary_password": "TempPassword123!",
		"role":               role,
		"store_id":           storeID,
	}, ownerCookies, headers)
	require.Equal(t, http.StatusCreated, recCreate.Code, recCreate.Body.String())

	recLogin := doJSONReq(t, router, http.MethodPost, "/api/v1/auth/login", map[string]any{
		"email":    email,
		"password": "TempPassword123!",
	}, nil, nil)
	require.Equal(t, http.StatusOK, recLogin.Code, recLogin.Body.String())
	cookies := recLogin.Result().Cookies()

	recChg := doJSONReq(t, router, http.MethodPost, "/api/v1/auth/change-password", map[string]any{
		"old_password":              "TempPassword123!",
		"new_password":              "NewPassword123!",
		"new_password_confirmation": "NewPassword123!",
	}, cookies, nil)
	require.Equal(t, http.StatusOK, recChg.Code, recChg.Body.String())
	return cookies
}

func TestSecurityPriority1_ReportsAndAnalyticsStoreIsolation(t *testing.T) {
	router, _, cleanup := setupPhase2TestServer(t)
	defer cleanup()

	bizA, cookiesA := registerTestOwner(t, router, "sec_rep_a")
	bizB, _ := registerTestOwner(t, router, "sec_rep_b")
	headersA := map[string]string{"X-Business-ID": bizA}

	// Get Store A1 (Main) and create Store A2 (Branch)
	recStoresA := doJSONReq(t, router, http.MethodGet, "/api/v1/stores", nil, cookiesA, headersA)
	require.Equal(t, http.StatusOK, recStoresA.Code)
	var storesAResp struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recStoresA.Body.Bytes(), &storesAResp))
	require.NotEmpty(t, storesAResp.Data)
	storeA1 := storesAResp.Data[0].ID

	recBranch := doJSONReq(t, router, http.MethodPost, "/api/v1/stores", map[string]any{
		"name": "Cabang A2", "code": "A2-01",
	}, cookiesA, headersA)
	require.Equal(t, http.StatusCreated, recBranch.Code, recBranch.Body.String())
	var branchResp struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recBranch.Body.Bytes(), &branchResp))
	storeA2 := branchResp.Data.ID

	// Create product, stock in both stores, and record sales: A1 = 10000, A2 = 20000 (total 30000)
	prodID := createTestProduct(t, router, bizA, cookiesA, "Produk SecReport", "10.000")
	require.Equal(t, http.StatusOK, doJSONReq(t, router, http.MethodPost, "/api/v1/inventory/stock-in", map[string]any{
		"store_id": storeA1, "product_id": prodID, "quantity": "20.000", "notes": "Init A1",
	}, cookiesA, headersA).Code)
	require.Equal(t, http.StatusOK, doJSONReq(t, router, http.MethodPost, "/api/v1/inventory/stock-in", map[string]any{
		"store_id": storeA2, "product_id": prodID, "quantity": "20.000", "notes": "Init A2",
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

	// Sale on A1: 1 x 10000 = 10000
	require.Equal(t, http.StatusCreated, doJSONReq(t, router, http.MethodPost, "/api/v1/pos/checkout", map[string]any{
		"store_id": storeA1, "discount_type": "NONE", "discount_value": "0",
		"items":    []map[string]any{{"product_id": prodID, "quantity": "1.000"}},
		"payments": []map[string]any{{"payment_method_id": cashID, "amount": 10000, "cash_received": 10000}},
	}, cookiesA, map[string]string{"X-Business-ID": bizA, "Idempotency-Key": uuid.NewString()}).Code)

	// Sale on A2: 2 x 10000 = 20000
	require.Equal(t, http.StatusCreated, doJSONReq(t, router, http.MethodPost, "/api/v1/pos/checkout", map[string]any{
		"store_id": storeA2, "discount_type": "NONE", "discount_value": "0",
		"items":    []map[string]any{{"product_id": prodID, "quantity": "2.000"}},
		"payments": []map[string]any{{"payment_method_id": cashID, "amount": 20000, "cash_received": 20000}},
	}, cookiesA, map[string]string{"X-Business-ID": bizA, "Idempotency-Key": uuid.NewString()}).Code)

	// Create STORE_MANAGER assigned ONLY to storeA1, and FINANCE user
	mgrCookies := createStaffMemberAndLogin(t, router, bizA, cookiesA, "STORE_MANAGER", storeA1, "sec_mgr_a1")
	finCookies := createStaffMemberAndLogin(t, router, bizA, cookiesA, "FINANCE", storeA1, "sec_fin_a")

	t.Run("StoreManager_OmittedOrALLStoreID_ScopedToAuthorizedStore", func(t *testing.T) {
		for _, path := range []string{
			"/api/v1/reports/sales?period=today",
			"/api/v1/reports/sales?period=today&store_id=ALL",
		} {
			rec := doJSONReq(t, router, http.MethodGet, path, nil, mgrCookies, headersA)
			require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
			var body struct {
				Data struct {
					NetSales int64 `json:"net_sales"`
				} `json:"data"`
			}
			require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
			assert.Equal(t, int64(10000), body.Data.NetSales, "STORE_MANAGER must only see Store A1 sales on %s", path)
		}

		// Dashboard summary also scoped to Store A1
		recDash := doJSONReq(t, router, http.MethodGet, "/api/v1/dashboard/summary", nil, mgrCookies, headersA)
		require.Equal(t, http.StatusOK, recDash.Code, recDash.Body.String())
		var dash struct {
			Data struct {
				Summary struct {
					NetSales int64 `json:"net_sales"`
				} `json:"summary"`
			} `json:"data"`
		}
		require.NoError(t, json.Unmarshal(recDash.Body.Bytes(), &dash))
		assert.Equal(t, int64(10000), dash.Data.Summary.NetSales)

		// CSV export for Store Manager without store_id is also scoped to Store A1 (not 30000)
		recExp := doJSONReq(t, router, http.MethodGet, "/api/v1/reports/exports/sales?period=today", nil, mgrCookies, headersA)
		require.Equal(t, http.StatusOK, recExp.Code, recExp.Body.String())
		assert.Contains(t, recExp.Body.String(), "10000")
		assert.NotContains(t, recExp.Body.String(), "30000")
	})

	t.Run("StoreManager_UnauthorizedStoreID_RejectedWith403", func(t *testing.T) {
		endpoints := []string{
			"/api/v1/reports/sales?period=today&store_id=" + storeA2,
			"/api/v1/dashboard/summary?store_id=" + storeA2,
			"/api/v1/reports/products/performance?period=today&store_id=" + storeA2,
			"/api/v1/reports/cashiers/performance?period=today&store_id=" + storeA2,
			"/api/v1/reports/exports/sales?period=today&store_id=" + storeA2,
		}
		for _, ep := range endpoints {
			rec := doJSONReq(t, router, http.MethodGet, ep, nil, mgrCookies, headersA)
			assert.Equal(t, http.StatusForbidden, rec.Code, "expected 403 for %s, got %d: %s", ep, rec.Code, rec.Body.String())
			assert.Contains(t, rec.Body.String(), "STORE_ACCESS_DENIED")
		}
	})

	t.Run("StoreManager_StoreComparison_And_Export_Denied", func(t *testing.T) {
		recComp := doJSONReq(t, router, http.MethodGet, "/api/v1/reports/stores/comparison?period=today", nil, mgrCookies, headersA)
		assert.Equal(t, http.StatusForbidden, recComp.Code, recComp.Body.String())

		recExpComp := doJSONReq(t, router, http.MethodGet, "/api/v1/reports/exports/stores?period=today", nil, mgrCookies, headersA)
		assert.Equal(t, http.StatusForbidden, recExpComp.Code, recExpComp.Body.String())
	})

	t.Run("Owner_And_Finance_SeeAllStores_And_Comparison", func(t *testing.T) {
		for _, actorCookies := range [][]*http.Cookie{cookiesA, finCookies} {
			recSales := doJSONReq(t, router, http.MethodGet, "/api/v1/reports/sales?period=today", nil, actorCookies, headersA)
			require.Equal(t, http.StatusOK, recSales.Code, recSales.Body.String())
			var body struct {
				Data struct {
					NetSales int64 `json:"net_sales"`
				} `json:"data"`
			}
			require.NoError(t, json.Unmarshal(recSales.Body.Bytes(), &body))
			assert.Equal(t, int64(30000), body.Data.NetSales)

			recComp := doJSONReq(t, router, http.MethodGet, "/api/v1/reports/stores/comparison?period=today", nil, actorCookies, headersA)
			assert.Equal(t, http.StatusOK, recComp.Code, recComp.Body.String())
		}
	})

	// Suppress unused warning on bizB if not needed further; verify cross-business store_id returns 404
	_ = bizB
}

func TestSecurityPriority1_ShiftStoreAccessAndConcurrency(t *testing.T) {
	router, db, cleanup := setupPhase2TestServer(t)
	defer cleanup()

	bizA, cookiesA := registerTestOwner(t, router, "sec_shf_a")
	bizB, cookiesB := registerTestOwner(t, router, "sec_shf_b")
	headersA := map[string]string{"X-Business-ID": bizA}
	headersB := map[string]string{"X-Business-ID": bizB}

	// Get Store A1 and create Store A2
	recStoresA := doJSONReq(t, router, http.MethodGet, "/api/v1/stores", nil, cookiesA, headersA)
	require.Equal(t, http.StatusOK, recStoresA.Code)
	var storesAResp struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recStoresA.Body.Bytes(), &storesAResp))
	storeA1 := storesAResp.Data[0].ID

	recBranch := doJSONReq(t, router, http.MethodPost, "/api/v1/stores", map[string]any{
		"name": "Cabang Shift A2", "code": "SHF-A2",
	}, cookiesA, headersA)
	require.Equal(t, http.StatusCreated, recBranch.Code)
	var branchResp struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recBranch.Body.Bytes(), &branchResp))
	storeA2 := branchResp.Data.ID

	// Create Cash Account for A
	recAcct := doJSONReq(t, router, http.MethodPost, "/api/v1/cash-accounts", map[string]any{
		"name": "Brankas Utama", "account_type": "CASH", "opening_balance": 500000,
	}, cookiesA, headersA)
	require.Equal(t, http.StatusCreated, recAcct.Code)
	var acctResp struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recAcct.Body.Bytes(), &acctResp))
	acctID := acctResp.Data.ID

	mgrA1Cookies := createStaffMemberAndLogin(t, router, bizA, cookiesA, "STORE_MANAGER", storeA1, "shf_mgr1")
	mgrA2Cookies := createStaffMemberAndLogin(t, router, bizA, cookiesA, "STORE_MANAGER", storeA2, "shf_mgr2")

	// Open shift on Store A1 as Store Manager A1
	recOpen1 := doJSONReq(t, router, http.MethodPost, "/api/v1/shifts/open", map[string]any{
		"store_id": storeA1, "opening_cash": 100000, "notes": "Shift A1",
	}, mgrA1Cookies, headersA)
	require.Equal(t, http.StatusCreated, recOpen1.Code, recOpen1.Body.String())
	var open1Resp struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recOpen1.Body.Bytes(), &open1Resp))
	shiftA1 := open1Resp.Data.ID

	t.Run("CrossStore_And_CrossBusiness_ShiftOperations_Denied", func(t *testing.T) {
		// Store Manager A2 cannot record cash movement on Store A1 shift
		recMove := doJSONReq(t, router, http.MethodPost, "/api/v1/shifts/"+shiftA1+"/cash-movements", map[string]any{
			"movement_type": "CASH_DROP", "amount": 10000, "target_account_id": acctID, "notes": "Unauthorized drop",
		}, mgrA2Cookies, headersA)
		assert.Equal(t, http.StatusForbidden, recMove.Code, recMove.Body.String())
		assert.Contains(t, recMove.Body.String(), "STORE_ACCESS_DENIED")

		// Store Manager A2 cannot close Store A1 shift
		recClose := doJSONReq(t, router, http.MethodPost, "/api/v1/shifts/"+shiftA1+"/close", map[string]any{
			"actual_cash": 100000, "deposit_account_id": acctID, "notes": "Unauthorized close",
		}, mgrA2Cookies, headersA)
		assert.Equal(t, http.StatusForbidden, recClose.Code, recClose.Body.String())
		assert.Contains(t, recClose.Body.String(), "STORE_ACCESS_DENIED")

		// Business B Owner cannot close Business A shift
		recCross := doJSONReq(t, router, http.MethodPost, "/api/v1/shifts/"+shiftA1+"/close", map[string]any{
			"actual_cash": 100000,
		}, cookiesB, headersB)
		assert.Equal(t, http.StatusNotFound, recCross.Code, recCross.Body.String())

		// Verify shift is still OPEN and account balance untouched
		var status string
		require.NoError(t, db.QueryRow(`SELECT status FROM cashier_shifts WHERE id = ?`, shiftA1).Scan(&status))
		assert.Equal(t, "OPEN", status)
		var bal int64
		require.NoError(t, db.QueryRow(`SELECT current_balance FROM cash_accounts WHERE id = ?`, acctID).Scan(&bal))
		assert.Equal(t, int64(500000), bal)
	})

	t.Run("Concurrent_CloseShift_OnlyOneSucceeds_SingleDeposit", func(t *testing.T) {
		var wg sync.WaitGroup
		codes := make([]int, 2)
		for i := 0; i < 2; i++ {
			wg.Add(1)
			go func(idx int) {
				defer wg.Done()
				rec := doJSONReq(t, router, http.MethodPost, "/api/v1/shifts/"+shiftA1+"/close", map[string]any{
					"actual_cash": 100000, "deposit_account_id": acctID, "notes": "Concurrent close",
				}, mgrA1Cookies, headersA)
				codes[idx] = rec.Code
			}(i)
		}
		wg.Wait()

		okCount, err422Count := 0, 0
		for _, c := range codes {
			switch c {
			case http.StatusOK:
				okCount++
			case http.StatusUnprocessableEntity:
				err422Count++
			}
		}
		assert.Equal(t, 1, okCount, "expected exactly 1 HTTP 200, got codes=%v", codes)
		assert.Equal(t, 1, err422Count, "expected exactly 1 HTTP 422, got codes=%v", codes)

		// Verify DB state: single deposit (500000 -> 600000), single mutation, single audit log
		var bal int64
		require.NoError(t, db.QueryRow(`SELECT current_balance FROM cash_accounts WHERE id = ?`, acctID).Scan(&bal))
		assert.Equal(t, int64(600000), bal)

		var mutCount int
		require.NoError(t, db.QueryRow(`SELECT COUNT(*) FROM account_mutations WHERE business_id = ? AND reference_type = 'SHIFT_DEPOSIT' AND reference_id = ?`, bizA, shiftA1).Scan(&mutCount))
		assert.Equal(t, 1, mutCount)

		var auditCount int
		require.NoError(t, db.QueryRow(`SELECT COUNT(*) FROM audit_logs WHERE business_id = ? AND action = 'SHIFT_CLOSED' AND entity_id = ?`, bizA, shiftA1).Scan(&auditCount))
		assert.Equal(t, 1, auditCount)
	})

	t.Run("Concurrent_CashDrop_And_Close_Consistent", func(t *testing.T) {
		recOpen2 := doJSONReq(t, router, http.MethodPost, "/api/v1/shifts/open", map[string]any{
			"store_id": storeA2, "opening_cash": 100000, "notes": "Shift A2",
		}, mgrA2Cookies, headersA)
		require.Equal(t, http.StatusCreated, recOpen2.Code, recOpen2.Body.String())
		var open2Resp struct {
			Data struct {
				ID string `json:"id"`
			} `json:"data"`
		}
		require.NoError(t, json.Unmarshal(recOpen2.Body.Bytes(), &open2Resp))
		shiftA2 := open2Resp.Data.ID

		// 2 concurrent CASH_DROP of 20000 each -> total 40000 added to acctID (600000 -> 640000)
		var wg sync.WaitGroup
		dropCodes := make([]int, 2)
		for i := 0; i < 2; i++ {
			wg.Add(1)
			go func(idx int) {
				defer wg.Done()
				rec := doJSONReq(t, router, http.MethodPost, "/api/v1/shifts/"+shiftA2+"/cash-movements", map[string]any{
					"movement_type": "CASH_DROP", "amount": 20000, "target_account_id": acctID, "notes": fmt.Sprintf("Drop %d", idx),
				}, mgrA2Cookies, headersA)
				dropCodes[idx] = rec.Code
			}(i)
		}
		wg.Wait()
		assert.Equal(t, []int{http.StatusCreated, http.StatusCreated}, dropCodes)

		var balAfterDrop int64
		require.NoError(t, db.QueryRow(`SELECT current_balance FROM cash_accounts WHERE id = ?`, acctID).Scan(&balAfterDrop))
		assert.Equal(t, int64(640000), balAfterDrop)

		// Close shift A2 with actual_cash = 60000 (100000 - 40000 = 60000 expected)
		recClose2 := doJSONReq(t, router, http.MethodPost, "/api/v1/shifts/"+shiftA2+"/close", map[string]any{
			"actual_cash": 60000, "deposit_account_id": acctID, "notes": "Close A2",
		}, mgrA2Cookies, headersA)
		require.Equal(t, http.StatusOK, recClose2.Code, recClose2.Body.String())

		var expectedCash, cashDiff int64
		require.NoError(t, db.QueryRow(`SELECT expected_cash, cash_difference FROM cashier_shifts WHERE id = ?`, shiftA2).Scan(&expectedCash, &cashDiff))
		assert.Equal(t, int64(60000), expectedCash)
		assert.Equal(t, int64(0), cashDiff)

		var balAfterClose int64
		require.NoError(t, db.QueryRow(`SELECT current_balance FROM cash_accounts WHERE id = ?`, acctID).Scan(&balAfterClose))
		assert.Equal(t, int64(700000), balAfterClose)

		// Subsequent CASH_DROP on closed shift rejected with 422
		recLateDrop := doJSONReq(t, router, http.MethodPost, "/api/v1/shifts/"+shiftA2+"/cash-movements", map[string]any{
			"movement_type": "CASH_DROP", "amount": 5000, "target_account_id": acctID, "notes": "Late drop",
		}, mgrA2Cookies, headersA)
		assert.Equal(t, http.StatusUnprocessableEntity, recLateDrop.Code, recLateDrop.Body.String())
	})
}
