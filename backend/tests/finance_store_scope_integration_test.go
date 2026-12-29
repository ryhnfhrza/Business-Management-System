//go:build integration

package tests

import (
	"encoding/json"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFinanceStoreScopeAndCashAccountIntegrity(t *testing.T) {
	router, db, cleanup := setupPhase2TestServer(t)
	defer cleanup()

	bizID, ownerCookies := registerTestOwner(t, router, "fin_scope_owner")
	headers := map[string]string{"X-Business-ID": bizID}

	// Fetch Store A (primary) and create Store B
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
		"name": "Cabang B Fin", "code": "CBF-01",
	}, ownerCookies, headers)
	require.Equal(t, http.StatusCreated, recBranch.Code, recBranch.Body.String())
	var branchResp struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recBranch.Body.Bytes(), &branchResp))
	storeB := branchResp.Data.ID

	// Create 3 cash accounts: Pusat (NULL), Cabang A, Cabang B
	createAcct := func(name string, storeID string, opening int64) string {
		body := map[string]any{
			"name": name, "account_type": "CASH", "opening_balance": opening,
		}
		if storeID != "" {
			body["store_id"] = storeID
		}
		rec := doJSONReq(t, router, http.MethodPost, "/api/v1/cash-accounts", body, ownerCookies, headers)
		require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
		var resp struct {
			Data struct {
				ID string `json:"id"`
			} `json:"data"`
		}
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
		return resp.Data.ID
	}
	acctPusat := createAcct("Kas Pusat", "", 100000)
	acctA := createAcct("Kas Cabang A", storeA, 50000)
	acctB := createAcct("Kas Cabang B", storeB, 50000)

	// Create expense category
	recCat := doJSONReq(t, router, http.MethodPost, "/api/v1/expense-categories", map[string]any{
		"name": "Operasional FinScope",
	}, ownerCookies, headers)
	require.Equal(t, http.StatusCreated, recCat.Code)
	var catResp struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recCat.Body.Bytes(), &catResp))
	expCatID := catResp.Data.ID

	today := time.Now().UTC().Format("2006-01-02")

	// 1 & 12: Owner creates Business-Level income with Pusat account
	recIncBiz := doJSONReq(t, router, http.MethodPost, "/api/v1/incomes", map[string]any{
		"amount": 100000, "description": "Income Pusat", "income_date": today,
		"payment_method": "CASH", "cash_account_id": acctPusat,
	}, ownerCookies, headers)
	require.Equal(t, http.StatusCreated, recIncBiz.Code, recIncBiz.Body.String())
	var incBizResp struct {
		Data struct {
			ID      string  `json:"id"`
			StoreID *string `json:"store_id"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recIncBiz.Body.Bytes(), &incBizResp))
	assert.Nil(t, incBizResp.Data.StoreID)

	// 2 & 12: Owner creates Business-Level expense with Pusat account
	recExpBiz := doJSONReq(t, router, http.MethodPost, "/api/v1/expenses", map[string]any{
		"category_id": expCatID, "amount": 20000, "description": "Expense Pusat",
		"expense_date": today, "payment_method": "CASH", "cash_account_id": acctPusat,
	}, ownerCookies, headers)
	require.Equal(t, http.StatusCreated, recExpBiz.Code, recExpBiz.Body.String())
	var expBizResp struct {
		Data struct {
			ID      string  `json:"id"`
			StoreID *string `json:"store_id"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recExpBiz.Body.Bytes(), &expBizResp))
	assert.Nil(t, expBizResp.Data.StoreID)

	// 3 & 14: Owner creates Store A income with Kas Cabang A
	recIncA := doJSONReq(t, router, http.MethodPost, "/api/v1/incomes", map[string]any{
		"store_id": storeA, "amount": 30000, "description": "Income Cabang A",
		"income_date": today, "payment_method": "CASH", "cash_account_id": acctA,
	}, ownerCookies, headers)
	require.Equal(t, http.StatusCreated, recIncA.Code, recIncA.Body.String())
	var incAResp struct {
		Data struct {
			ID      string  `json:"id"`
			StoreID *string `json:"store_id"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recIncA.Body.Bytes(), &incAResp))
	require.NotNil(t, incAResp.Data.StoreID)
	assert.Equal(t, storeA, *incAResp.Data.StoreID)

	// 4 & 14: Owner creates Store B expense with Kas Cabang B
	recExpB := doJSONReq(t, router, http.MethodPost, "/api/v1/expenses", map[string]any{
		"store_id": storeB, "category_id": expCatID, "amount": 15000, "description": "Expense Cabang B",
		"expense_date": today, "payment_method": "CASH", "cash_account_id": acctB,
	}, ownerCookies, headers)
	require.Equal(t, http.StatusCreated, recExpB.Code, recExpB.Body.String())
	var expBResp struct {
		Data struct {
			ID      string  `json:"id"`
			StoreID *string `json:"store_id"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recExpB.Body.Bytes(), &expBResp))
	require.NotNil(t, expBResp.Data.StoreID)
	assert.Equal(t, storeB, *expBResp.Data.StoreID)

	// 15: Cabang A expense + Kas Pusat (allowed)
	recExpAPusat := doJSONReq(t, router, http.MethodPost, "/api/v1/expenses", map[string]any{
		"store_id": storeA, "category_id": expCatID, "amount": 5000, "description": "Expense A pakai Pusat",
		"expense_date": today, "payment_method": "CASH", "cash_account_id": acctPusat,
	}, ownerCookies, headers)
	require.Equal(t, http.StatusCreated, recExpAPusat.Code, recExpAPusat.Body.String())

	// 5: GetByID returns store_id properly
	recGetIncA := doJSONReq(t, router, http.MethodGet, "/api/v1/incomes/"+incAResp.Data.ID, nil, ownerCookies, headers)
	require.Equal(t, http.StatusOK, recGetIncA.Code)
	assert.Contains(t, recGetIncA.Body.String(), storeA)

	// 6 & 7: List filter Cabang A vs ALL
	recListA := doJSONReq(t, router, http.MethodGet, "/api/v1/incomes?store_id="+storeA, nil, ownerCookies, headers)
	require.Equal(t, http.StatusOK, recListA.Code)
	assert.Contains(t, recListA.Body.String(), "Income Cabang A")
	assert.NotContains(t, recListA.Body.String(), "Income Pusat")

	recListAll := doJSONReq(t, router, http.MethodGet, "/api/v1/incomes", nil, ownerCookies, headers)
	require.Equal(t, http.StatusOK, recListAll.Code)
	assert.Contains(t, recListAll.Body.String(), "Income Cabang A")
	assert.Contains(t, recListAll.Body.String(), "Income Pusat")

	// 8, 9, 10, 11: Dashboard, Income Report, Expense Report, Profit & Loss consistency
	// Totals: Pusat Inc=100k, Exp=20k | A Inc=30k, Exp=5k | B Inc=0, Exp=15k -> ALL Inc=130k, Exp=40k
	recDashA := doJSONReq(t, router, http.MethodGet, "/api/v1/dashboard/summary?period=today&store_id="+storeA, nil, ownerCookies, headers)
	require.Equal(t, http.StatusOK, recDashA.Code)
	var dashA struct {
		Data struct {
			Summary struct {
				OtherIncome   int64 `json:"other_income"`
				TotalExpenses int64 `json:"total_expenses"`
			} `json:"summary"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recDashA.Body.Bytes(), &dashA))
	assert.Equal(t, int64(30000), dashA.Data.Summary.OtherIncome)
	assert.Equal(t, int64(5000), dashA.Data.Summary.TotalExpenses)

	recDashAll := doJSONReq(t, router, http.MethodGet, "/api/v1/dashboard/summary?period=today&store_id=ALL", nil, ownerCookies, headers)
	require.Equal(t, http.StatusOK, recDashAll.Code)
	var dashAll struct {
		Data struct {
			Summary struct {
				OtherIncome   int64 `json:"other_income"`
				TotalExpenses int64 `json:"total_expenses"`
			} `json:"summary"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recDashAll.Body.Bytes(), &dashAll))
	assert.Equal(t, int64(130000), dashAll.Data.Summary.OtherIncome)
	assert.Equal(t, int64(40000), dashAll.Data.Summary.TotalExpenses)

	recRepExpA := doJSONReq(t, router, http.MethodGet, "/api/v1/reports/expenses?period=today&store_id="+storeA, nil, ownerCookies, headers)
	require.Equal(t, http.StatusOK, recRepExpA.Code)
	assert.Contains(t, recRepExpA.Body.String(), `"total_amount":5000`)

	// 13, 16, 17: Invalid cash account store combinations rejected & DB balance unchanged
	var balPusatBefore, balABefore, balBBefore int64
	require.NoError(t, db.QueryRow(`SELECT current_balance FROM cash_accounts WHERE id = ?`, acctPusat).Scan(&balPusatBefore))
	require.NoError(t, db.QueryRow(`SELECT current_balance FROM cash_accounts WHERE id = ?`, acctA).Scan(&balABefore))
	require.NoError(t, db.QueryRow(`SELECT current_balance FROM cash_accounts WHERE id = ?`, acctB).Scan(&balBBefore))

	// Business-level + Kas Cabang A -> REJECTED
	recBadBiz := doJSONReq(t, router, http.MethodPost, "/api/v1/expenses", map[string]any{
		"category_id": expCatID, "amount": 1000, "description": "Invalid Biz+A",
		"expense_date": today, "payment_method": "CASH", "cash_account_id": acctA,
	}, ownerCookies, headers)
	assert.Equal(t, http.StatusBadRequest, recBadBiz.Code)

	// Cabang A + Kas Cabang B -> REJECTED
	recBadCross := doJSONReq(t, router, http.MethodPost, "/api/v1/incomes", map[string]any{
		"store_id": storeA, "amount": 1000, "description": "Invalid A+B",
		"income_date": today, "payment_method": "CASH", "cash_account_id": acctB,
	}, ownerCookies, headers)
	assert.Equal(t, http.StatusBadRequest, recBadCross.Code)

	var balPusatAfter, balAAfter, balBAfter int64
	require.NoError(t, db.QueryRow(`SELECT current_balance FROM cash_accounts WHERE id = ?`, acctPusat).Scan(&balPusatAfter))
	require.NoError(t, db.QueryRow(`SELECT current_balance FROM cash_accounts WHERE id = ?`, acctA).Scan(&balAAfter))
	require.NoError(t, db.QueryRow(`SELECT current_balance FROM cash_accounts WHERE id = ?`, acctB).Scan(&balBAfter))
	assert.Equal(t, balPusatBefore, balPusatAfter)
	assert.Equal(t, balABefore, balAAfter)
	assert.Equal(t, balBBefore, balBAfter)

	// 27 & 28: Update cannot change store_id or cash-linked amount
	recUpdStore := doJSONReq(t, router, http.MethodPatch, "/api/v1/incomes/"+incAResp.Data.ID, map[string]any{
		"store_id": storeB, "amount": 30000, "description": "Move Store", "income_date": today,
	}, ownerCookies, headers)
	assert.Equal(t, http.StatusBadRequest, recUpdStore.Code)

	recUpdAmt := doJSONReq(t, router, http.MethodPatch, "/api/v1/incomes/"+incAResp.Data.ID, map[string]any{
		"amount": 99999, "description": "Change Amount", "income_date": today,
	}, ownerCookies, headers)
	assert.Equal(t, http.StatusBadRequest, recUpdAmt.Code)

	// 19-26: STORE_MANAGER (Cabang A) authorization
	mgrCookies := createStaffMemberAndLogin(t, router, bizID, ownerCookies, "STORE_MANAGER", storeA, "fin_mgr_a")

	// Grant finance permissions to STORE_MANAGER member via permission override so we test store-scope enforcement
	recMembers := doJSONReq(t, router, http.MethodGet, "/api/v1/businesses/"+bizID+"/members", nil, ownerCookies, headers)
	require.Equal(t, http.StatusOK, recMembers.Code)
	var membersResp struct {
		Data []struct {
			MembershipID string `json:"membership_id"`
			Role         string `json:"role"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recMembers.Body.Bytes(), &membersResp))
	var mgrMemberID string
	for _, m := range membersResp.Data {
		if m.Role == "STORE_MANAGER" {
			mgrMemberID = m.MembershipID
		}
	}
	require.NotEmpty(t, mgrMemberID)
	require.Equal(t, http.StatusOK, doJSONReq(t, router, http.MethodPut, "/api/v1/businesses/"+bizID+"/members/"+mgrMemberID+"/permissions", map[string]any{
		"permissions": []string{"finance.view", "income.create", "income.update", "income.void", "expense.create", "expense.update", "expense.void"},
	}, ownerCookies, headers).Code)

	// 19: Create on own store succeeds (even when store_id omitted)
	recMgrCreate := doJSONReq(t, router, http.MethodPost, "/api/v1/incomes", map[string]any{
		"amount": 12000, "description": "Mgr Cabang A Income", "income_date": today, "payment_method": "CASH",
	}, mgrCookies, headers)
	require.Equal(t, http.StatusCreated, recMgrCreate.Code, recMgrCreate.Body.String())
	var mgrIncResp struct {
		Data struct {
			ID      string  `json:"id"`
			StoreID *string `json:"store_id"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recMgrCreate.Body.Bytes(), &mgrIncResp))
	require.NotNil(t, mgrIncResp.Data.StoreID)
	assert.Equal(t, storeA, *mgrIncResp.Data.StoreID)

	// 20 & 21: Create Business-Level ("ALL") or other store (storeB) rejected
	assert.Equal(t, http.StatusForbidden, doJSONReq(t, router, http.MethodPost, "/api/v1/incomes", map[string]any{
		"store_id": "ALL", "amount": 5000, "description": "Mgr ALL", "income_date": today,
	}, mgrCookies, headers).Code)
	assert.Equal(t, http.StatusForbidden, doJSONReq(t, router, http.MethodPost, "/api/v1/expenses", map[string]any{
		"store_id": storeB, "category_id": expCatID, "amount": 5000, "description": "Mgr B", "expense_date": today,
	}, mgrCookies, headers).Code)

	// 22, 23, 24, 25, 26: Read/Update/Void isolation
	assert.Equal(t, http.StatusOK, doJSONReq(t, router, http.MethodGet, "/api/v1/incomes/"+incAResp.Data.ID, nil, mgrCookies, headers).Code)
	assert.Equal(t, http.StatusForbidden, doJSONReq(t, router, http.MethodGet, "/api/v1/incomes/"+incBizResp.Data.ID, nil, mgrCookies, headers).Code)
	assert.Equal(t, http.StatusForbidden, doJSONReq(t, router, http.MethodGet, "/api/v1/expenses/"+expBResp.Data.ID, nil, mgrCookies, headers).Code)
	assert.Equal(t, http.StatusForbidden, doJSONReq(t, router, http.MethodPost, "/api/v1/expenses/"+expBResp.Data.ID+"/void", nil, mgrCookies, headers).Code)
	assert.Equal(t, http.StatusForbidden, doJSONReq(t, router, http.MethodGet, "/api/v1/incomes?store_id="+storeB, nil, mgrCookies, headers).Code)

	recMgrListAll := doJSONReq(t, router, http.MethodGet, "/api/v1/incomes?store_id=ALL", nil, mgrCookies, headers)
	require.Equal(t, http.StatusOK, recMgrListAll.Code)
	assert.Contains(t, recMgrListAll.Body.String(), "Income Cabang A")
	assert.NotContains(t, recMgrListAll.Body.String(), "Income Pusat")

	// 18 & 29: Concurrent void on incAResp (cash-linked): only 1 succeeds, balance restored once
	var wg sync.WaitGroup
	codes := make([]int, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			rec := doJSONReq(t, router, http.MethodPost, "/api/v1/incomes/"+incAResp.Data.ID+"/void", nil, ownerCookies, headers)
			codes[idx] = rec.Code
		}(i)
	}
	wg.Wait()
	assert.ElementsMatch(t, []int{http.StatusOK, http.StatusUnprocessableEntity}, codes)

	var balAFinal int64
	require.NoError(t, db.QueryRow(`SELECT current_balance FROM cash_accounts WHERE id = ?`, acctA).Scan(&balAFinal))
	assert.Equal(t, int64(50000), balAFinal)

	var voidMutCount int
	require.NoError(t, db.QueryRow(`SELECT COUNT(*) FROM account_mutations WHERE reference_id = ? AND reference_type = 'INCOME_VOID'`, incAResp.Data.ID).Scan(&voidMutCount))
	assert.Equal(t, 1, voidMutCount)

	var auditVoidCount int
	require.NoError(t, db.QueryRow(`SELECT COUNT(*) FROM audit_logs WHERE entity_id = ? AND action = 'INCOME_VOIDED'`, incAResp.Data.ID).Scan(&auditVoidCount))
	assert.Equal(t, 1, auditVoidCount)

	// 31: FINANCE role sees ALL (Business-Level + Stores) and can filter by store
	finCookies := createStaffMemberAndLogin(t, router, bizID, ownerCookies, "FINANCE", storeA, "fin_role_user")
	recFinAll := doJSONReq(t, router, http.MethodGet, "/api/v1/incomes?store_id=ALL", nil, finCookies, headers)
	require.Equal(t, http.StatusOK, recFinAll.Code)
	assert.Contains(t, recFinAll.Body.String(), "Income Pusat")
	assert.Contains(t, recFinAll.Body.String(), "Mgr Cabang A Income")

	recFinStoreB := doJSONReq(t, router, http.MethodGet, "/api/v1/expenses?store_id="+storeB, nil, finCookies, headers)
	require.Equal(t, http.StatusOK, recFinStoreB.Code)
	assert.Contains(t, recFinStoreB.Body.String(), "Expense Cabang B")
	assert.NotContains(t, recFinStoreB.Body.String(), "Expense Pusat")

	// 32: Reversal on INACTIVE cash account still succeeds according to agreed rule
	_, err := db.Exec(`UPDATE cash_accounts SET is_active = FALSE WHERE id = ? AND business_id = ?`, acctB, bizID)
	require.NoError(t, err)
	recVoidExpB := doJSONReq(t, router, http.MethodPost, "/api/v1/expenses/"+expBResp.Data.ID+"/void", nil, ownerCookies, headers)
	require.Equal(t, http.StatusOK, recVoidExpB.Code, recVoidExpB.Body.String())

	var balBFinal int64
	require.NoError(t, db.QueryRow(`SELECT current_balance FROM cash_accounts WHERE id = ?`, acctB).Scan(&balBFinal))
	assert.Equal(t, int64(50000), balBFinal)
}
