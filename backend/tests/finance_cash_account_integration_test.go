//go:build integration

package tests

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"sync"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"business-management-saas/backend/internal/app"
	"business-management-saas/backend/pkg/response"
	"business-management-saas/backend/tests/testutil"
)

func TestFinance_CashAccountIntegration_And_Isolation(t *testing.T) {
	db, cfg, cleanup := testutil.OpenTestDB(t)
	defer cleanup()

	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	router := app.NewRouter(cfg, db, log)

	ownerA := testutil.RegisterOwner(t, router, "fca_a")
	ownerB := testutil.RegisterOwner(t, router, "fca_b")
	headersA := map[string]string{"X-Business-ID": ownerA.BusinessID}
	headersB := map[string]string{"X-Business-ID": ownerB.BusinessID}

	// Create cash account for Business A (opening balance 500.000) and Business B (opening balance 300.000)
	recAcctA := doJSONReq(t, router, http.MethodPost, "/api/v1/cash-accounts", map[string]any{
		"name": "Kas Utama A", "account_type": "CASH", "opening_balance": 500000,
	}, ownerA.Cookies, headersA)
	require.Equal(t, http.StatusCreated, recAcctA.Code, recAcctA.Body.String())
	var acctAResp struct{ Data struct{ ID string } }
	require.NoError(t, json.Unmarshal(recAcctA.Body.Bytes(), &acctAResp))
	acctA := acctAResp.Data.ID

	recAcctB := doJSONReq(t, router, http.MethodPost, "/api/v1/cash-accounts", map[string]any{
		"name": "Kas Utama B", "account_type": "CASH", "opening_balance": 300000,
	}, ownerB.Cookies, headersB)
	require.Equal(t, http.StatusCreated, recAcctB.Code)
	var acctBResp struct{ Data struct{ ID string } }
	require.NoError(t, json.Unmarshal(recAcctB.Body.Bytes(), &acctBResp))
	acctB := acctBResp.Data.ID

	var expCatA, incCatA string
	require.NoError(t, db.QueryRow(`SELECT id FROM expense_categories WHERE business_id = ? LIMIT 1`, ownerA.BusinessID).Scan(&expCatA))
	require.NoError(t, db.QueryRow(`SELECT id FROM income_categories WHERE business_id = ? LIMIT 1`, ownerA.BusinessID).Scan(&incCatA))

	t.Run("Valid expense with cash_account_id updates balance and records OUT mutation atomically", func(t *testing.T) {
		rec := doJSONReq(t, router, http.MethodPost, "/api/v1/expenses", map[string]any{
			"category_id":     expCatA,
			"amount":          120000,
			"description":     "Beli perlengkapan kasir",
			"expense_date":    "2026-12-22",
			"payment_method":  "CASH",
			"cash_account_id": acctA,
		}, ownerA.Cookies, headersA)
		require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())

		var bal int64
		require.NoError(t, db.QueryRow(`SELECT current_balance FROM cash_accounts WHERE id = ?`, acctA).Scan(&bal))
		assert.Equal(t, int64(380000), bal)

		var mutType string
		var mutAmt, balBefore, balAfter int64
		require.NoError(t, db.QueryRow(`
			SELECT mutation_type, amount, balance_before, balance_after
			FROM account_mutations
			WHERE business_id = ? AND account_id = ? AND reference_type = 'EXPENSE'
			ORDER BY created_at DESC LIMIT 1
		`, ownerA.BusinessID, acctA).Scan(&mutType, &mutAmt, &balBefore, &balAfter))
		assert.Equal(t, "OUT", mutType)
		assert.Equal(t, int64(120000), mutAmt)
		assert.Equal(t, int64(500000), balBefore)
		assert.Equal(t, int64(380000), balAfter)
	})

	t.Run("Valid income with cash_account_id updates balance and records IN mutation atomically", func(t *testing.T) {
		rec := doJSONReq(t, router, http.MethodPost, "/api/v1/incomes", map[string]any{
			"category_id":     incCatA,
			"amount":          70000,
			"description":     "Pendapatan sewa tempat",
			"income_date":     "2026-12-22",
			"payment_method":  "CASH",
			"cash_account_id": acctA,
		}, ownerA.Cookies, headersA)
		require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())

		var bal int64
		require.NoError(t, db.QueryRow(`SELECT current_balance FROM cash_accounts WHERE id = ?`, acctA).Scan(&bal))
		assert.Equal(t, int64(450000), bal)

		var mutType string
		var mutAmt, balBefore, balAfter int64
		require.NoError(t, db.QueryRow(`
			SELECT mutation_type, amount, balance_before, balance_after
			FROM account_mutations
			WHERE business_id = ? AND account_id = ? AND reference_type = 'INCOME'
			ORDER BY created_at DESC LIMIT 1
		`, ownerA.BusinessID, acctA).Scan(&mutType, &mutAmt, &balBefore, &balAfter))
		assert.Equal(t, "IN", mutType)
		assert.Equal(t, int64(70000), mutAmt)
		assert.Equal(t, int64(380000), balBefore)
		assert.Equal(t, int64(450000), balAfter)
	})

	t.Run("Expense and income reject cross-business cash_account_id without mutating DB", func(t *testing.T) {
		recExp := doJSONReq(t, router, http.MethodPost, "/api/v1/expenses", map[string]any{
			"category_id":     expCatA,
			"amount":          10000,
			"description":     "Cross tenant expense",
			"expense_date":    "2026-12-22",
			"cash_account_id": acctB,
		}, ownerA.Cookies, headersA)
		assert.Equal(t, http.StatusNotFound, recExp.Code)
		var eb response.ErrorBody
		require.NoError(t, json.Unmarshal(recExp.Body.Bytes(), &eb))
		assert.Equal(t, "RESOURCE_NOT_FOUND", eb.Error.Code)

		recInc := doJSONReq(t, router, http.MethodPost, "/api/v1/incomes", map[string]any{
			"category_id":     incCatA,
			"amount":          10000,
			"description":     "Cross tenant income",
			"income_date":     "2026-12-22",
			"cash_account_id": acctB,
		}, ownerA.Cookies, headersA)
		assert.Equal(t, http.StatusNotFound, recInc.Code)

		var balB int64
		require.NoError(t, db.QueryRow(`SELECT current_balance FROM cash_accounts WHERE id = ?`, acctB).Scan(&balB))
		assert.Equal(t, int64(300000), balB)
	})

	t.Run("Expense rejects inactive cash account and insufficient balance", func(t *testing.T) {
		// Create inactive account for Business A
		inactiveID := uuid.NewString()
		_, err := db.Exec(`INSERT INTO cash_accounts (id, business_id, name, account_type, current_balance, is_active) VALUES (?, ?, 'Kas Nonaktif', 'CASH', 100000, FALSE)`, inactiveID, ownerA.BusinessID)
		require.NoError(t, err)

		recInactive := doJSONReq(t, router, http.MethodPost, "/api/v1/expenses", map[string]any{
			"category_id":     expCatA,
			"amount":          10000,
			"description":     "Inactive account expense",
			"expense_date":    "2026-12-22",
			"cash_account_id": inactiveID,
		}, ownerA.Cookies, headersA)
		assert.Equal(t, http.StatusBadRequest, recInactive.Code)

		// Insufficient balance on acctA (450.000 < 900.000)
		recInsuff := doJSONReq(t, router, http.MethodPost, "/api/v1/expenses", map[string]any{
			"category_id":     expCatA,
			"amount":          900000,
			"description":     "Over balance expense",
			"expense_date":    "2026-12-22",
			"cash_account_id": acctA,
		}, ownerA.Cookies, headersA)
		assert.Equal(t, http.StatusUnprocessableEntity, recInsuff.Code)

		var balA int64
		require.NoError(t, db.QueryRow(`SELECT current_balance FROM cash_accounts WHERE id = ?`, acctA).Scan(&balA))
		assert.Equal(t, int64(450000), balA)
	})

	t.Run("Expense without cash_account_id still succeeds and leaves cash account unchanged", func(t *testing.T) {
		rec := doJSONReq(t, router, http.MethodPost, "/api/v1/expenses", map[string]any{
			"category_id":  expCatA,
			"amount":       25000,
			"description":  "Expense tanpa akun kas",
			"expense_date": "2026-12-22",
		}, ownerA.Cookies, headersA)
		require.Equal(t, http.StatusCreated, rec.Code)

		var balA int64
		require.NoError(t, db.QueryRow(`SELECT current_balance FROM cash_accounts WHERE id = ?`, acctA).Scan(&balA))
		assert.Equal(t, int64(450000), balA)
	})
}

func TestFinance_VoidIncome_And_VoidExpense_CashAccountReversal_Concurrency(t *testing.T) {
	db, cfg, cleanup := testutil.OpenTestDB(t)
	defer cleanup()

	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	router := app.NewRouter(cfg, db, log)
	owner := testutil.RegisterOwner(t, router, "fvoid")
	headers := map[string]string{"X-Business-ID": owner.BusinessID}

	var expCat, incCat string
	require.NoError(t, db.QueryRow(`SELECT id FROM expense_categories WHERE business_id = ? LIMIT 1`, owner.BusinessID).Scan(&expCat))
	require.NoError(t, db.QueryRow(`SELECT id FROM income_categories WHERE business_id = ? LIMIT 1`, owner.BusinessID).Scan(&incCat))

	createAcct := func(name string, opening int64) string {
		rec := doJSONReq(t, router, http.MethodPost, "/api/v1/cash-accounts", map[string]any{
			"name": name, "account_type": "CASH", "opening_balance": opening,
		}, owner.Cookies, headers)
		require.Equal(t, http.StatusCreated, rec.Code)
		var out struct{ Data struct{ ID string } }
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &out))
		return out.Data.ID
	}

	t.Run("VoidIncome active, inactive, insufficient balance, and concurrent void", func(t *testing.T) {
		acctID := createAcct("Kas Void Income", 100000)

		// Create income 200.000 -> balance becomes 300.000
		recInc := doJSONReq(t, router, http.MethodPost, "/api/v1/incomes", map[string]any{
			"category_id": incCat, "amount": 200000, "description": "Income 1", "income_date": "2026-12-22", "cash_account_id": acctID,
		}, owner.Cookies, headers)
		require.Equal(t, http.StatusCreated, recInc.Code)
		var incResp struct{ Data struct{ ID string } }
		require.NoError(t, json.Unmarshal(recInc.Body.Bytes(), &incResp))
		incID := incResp.Data.ID

		// Concurrent void -> strictly 1 succeeds, 1 fails, balance becomes 100.000
		var wg sync.WaitGroup
		codes := make([]int, 2)
		for i := 0; i < 2; i++ {
			wg.Add(1)
			go func(idx int) {
				defer wg.Done()
				codes[idx] = doJSONReq(t, router, http.MethodPost, "/api/v1/incomes/"+incID+"/void", nil, owner.Cookies, headers).Code
			}(i)
		}
		wg.Wait()
		okCnt := 0
		for _, c := range codes {
			if c == http.StatusOK {
				okCnt++
			}
		}
		assert.Equal(t, 1, okCnt)

		var bal int64
		var voidMutCnt int
		require.NoError(t, db.QueryRow(`SELECT current_balance FROM cash_accounts WHERE id = ?`, acctID).Scan(&bal))
		require.NoError(t, db.QueryRow(`SELECT COUNT(*) FROM account_mutations WHERE account_id = ? AND reference_type = 'INCOME_VOID' AND reference_id = ? AND mutation_type = 'OUT'`, acctID, incID).Scan(&voidMutCnt))
		assert.Equal(t, int64(100000), bal)
		assert.Equal(t, 1, voidMutCnt)

		// Insufficient balance on VoidIncome: create income 150.000 (bal=250.000), spend 200.000 (bal=50.000), void income -> 422
		recInc2 := doJSONReq(t, router, http.MethodPost, "/api/v1/incomes", map[string]any{
			"category_id": incCat, "amount": 150000, "description": "Income 2", "income_date": "2026-12-22", "cash_account_id": acctID,
		}, owner.Cookies, headers)
		require.Equal(t, http.StatusCreated, recInc2.Code)
		var inc2Resp struct{ Data struct{ ID string } }
		require.NoError(t, json.Unmarshal(recInc2.Body.Bytes(), &inc2Resp))

		require.Equal(t, http.StatusCreated, doJSONReq(t, router, http.MethodPost, "/api/v1/expenses", map[string]any{
			"category_id": expCat, "amount": 200000, "description": "Spend", "expense_date": "2026-12-22", "cash_account_id": acctID,
		}, owner.Cookies, headers).Code)

		recFailVoid := doJSONReq(t, router, http.MethodPost, "/api/v1/incomes/"+inc2Resp.Data.ID+"/void", nil, owner.Cookies, headers)
		assert.Equal(t, http.StatusUnprocessableEntity, recFailVoid.Code)
		var eb response.ErrorBody
		require.NoError(t, json.Unmarshal(recFailVoid.Body.Bytes(), &eb))
		assert.Equal(t, "INSUFFICIENT_BALANCE", eb.Error.Code)

		var inc2Status string
		require.NoError(t, db.QueryRow(`SELECT status FROM incomes WHERE id = ?`, inc2Resp.Data.ID).Scan(&inc2Status))
		assert.Equal(t, "ACTIVE", inc2Status)

		// VoidIncome on inactive cash account is allowed
		acctInact := createAcct("Kas Inact Income", 100000)
		recInc3 := doJSONReq(t, router, http.MethodPost, "/api/v1/incomes", map[string]any{
			"category_id": incCat, "amount": 40000, "description": "Income inactive acct", "income_date": "2026-12-22", "cash_account_id": acctInact,
		}, owner.Cookies, headers)
		require.Equal(t, http.StatusCreated, recInc3.Code)
		var inc3Resp struct{ Data struct{ ID string } }
		require.NoError(t, json.Unmarshal(recInc3.Body.Bytes(), &inc3Resp))

		_, err := db.Exec(`UPDATE cash_accounts SET is_active = FALSE WHERE id = ?`, acctInact)
		require.NoError(t, err)

		require.Equal(t, http.StatusOK, doJSONReq(t, router, http.MethodPost, "/api/v1/incomes/"+inc3Resp.Data.ID+"/void", nil, owner.Cookies, headers).Code)
		require.NoError(t, db.QueryRow(`SELECT current_balance FROM cash_accounts WHERE id = ?`, acctInact).Scan(&bal))
		assert.Equal(t, int64(100000), bal)
	})

	t.Run("VoidExpense active, inactive, and concurrent void", func(t *testing.T) {
		acctID := createAcct("Kas Void Expense", 500000)
		recExp := doJSONReq(t, router, http.MethodPost, "/api/v1/expenses", map[string]any{
			"category_id": expCat, "amount": 150000, "description": "Expense 1", "expense_date": "2026-12-22", "cash_account_id": acctID,
		}, owner.Cookies, headers)
		require.Equal(t, http.StatusCreated, recExp.Code)
		var expResp struct{ Data struct{ ID string } }
		require.NoError(t, json.Unmarshal(recExp.Body.Bytes(), &expResp))
		expID := expResp.Data.ID

		// Concurrent void -> strictly 1 succeeds, balance restored once to 500.000
		var wg sync.WaitGroup
		codes := make([]int, 2)
		for i := 0; i < 2; i++ {
			wg.Add(1)
			go func(idx int) {
				defer wg.Done()
				codes[idx] = doJSONReq(t, router, http.MethodPost, "/api/v1/expenses/"+expID+"/void", nil, owner.Cookies, headers).Code
			}(i)
		}
		wg.Wait()
		okCnt := 0
		for _, c := range codes {
			if c == http.StatusOK {
				okCnt++
			}
		}
		assert.Equal(t, 1, okCnt)

		var bal int64
		var voidMutCnt int
		require.NoError(t, db.QueryRow(`SELECT current_balance FROM cash_accounts WHERE id = ?`, acctID).Scan(&bal))
		require.NoError(t, db.QueryRow(`SELECT COUNT(*) FROM account_mutations WHERE account_id = ? AND reference_type = 'EXPENSE_VOID' AND reference_id = ? AND mutation_type = 'IN'`, acctID, expID).Scan(&voidMutCnt))
		assert.Equal(t, int64(500000), bal)
		assert.Equal(t, 1, voidMutCnt)

		// VoidExpense on inactive cash account is allowed
		acctInact := createAcct("Kas Inact Expense", 200000)
		recExp2 := doJSONReq(t, router, http.MethodPost, "/api/v1/expenses", map[string]any{
			"category_id": expCat, "amount": 50000, "description": "Expense inactive acct", "expense_date": "2026-12-22", "cash_account_id": acctInact,
		}, owner.Cookies, headers)
		require.Equal(t, http.StatusCreated, recExp2.Code)
		var exp2Resp struct{ Data struct{ ID string } }
		require.NoError(t, json.Unmarshal(recExp2.Body.Bytes(), &exp2Resp))

		_, err := db.Exec(`UPDATE cash_accounts SET is_active = FALSE WHERE id = ?`, acctInact)
		require.NoError(t, err)

		require.Equal(t, http.StatusOK, doJSONReq(t, router, http.MethodPost, "/api/v1/expenses/"+exp2Resp.Data.ID+"/void", nil, owner.Cookies, headers).Code)
		require.NoError(t, db.QueryRow(`SELECT current_balance FROM cash_accounts WHERE id = ?`, acctInact).Scan(&bal))
		assert.Equal(t, int64(200000), bal)
	})

	t.Run("UpdateIncome and UpdateExpense enforce cash_account_id and amount immutability", func(t *testing.T) {
		acctID := createAcct("Kas Update", 300000)

		// Expense WITH cash_account_id
		recExp := doJSONReq(t, router, http.MethodPost, "/api/v1/expenses", map[string]any{
			"category_id": expCat, "amount": 50000, "description": "Awal", "expense_date": "2026-12-22", "cash_account_id": acctID,
		}, owner.Cookies, headers)
		require.Equal(t, http.StatusCreated, recExp.Code)
		var expResp struct{ Data struct{ ID string } }
		require.NoError(t, json.Unmarshal(recExp.Body.Bytes(), &expResp))

		// Changing amount -> 400
		assert.Equal(t, http.StatusBadRequest, doJSONReq(t, router, http.MethodPatch, "/api/v1/expenses/"+expResp.Data.ID, map[string]any{
			"category_id": expCat, "amount": 75000, "description": "Ubah nominal", "expense_date": "2026-12-22",
		}, owner.Cookies, headers).Code)

		// Changing cash_account_id -> 400
		assert.Equal(t, http.StatusBadRequest, doJSONReq(t, router, http.MethodPatch, "/api/v1/expenses/"+expResp.Data.ID, map[string]any{
			"category_id": expCat, "amount": 50000, "description": "Ubah akun", "expense_date": "2026-12-22", "cash_account_id": uuid.NewString(),
		}, owner.Cookies, headers).Code)

		// Updating metadata only (same amount) -> 200 without extra mutations
		assert.Equal(t, http.StatusOK, doJSONReq(t, router, http.MethodPatch, "/api/v1/expenses/"+expResp.Data.ID, map[string]any{
			"category_id": expCat, "amount": 50000, "description": "Deskripsi diperbarui", "expense_date": "2026-12-22",
		}, owner.Cookies, headers).Code)

		// Expense WITHOUT cash_account_id -> changing amount allowed (200), adding cash_account_id rejected (400)
		recExpNoAcct := doJSONReq(t, router, http.MethodPost, "/api/v1/expenses", map[string]any{
			"category_id": expCat, "amount": 20000, "description": "Tanpa akun", "expense_date": "2026-12-22",
		}, owner.Cookies, headers)
		require.Equal(t, http.StatusCreated, recExpNoAcct.Code)
		var expNoAcctResp struct{ Data struct{ ID string } }
		require.NoError(t, json.Unmarshal(recExpNoAcct.Body.Bytes(), &expNoAcctResp))

		assert.Equal(t, http.StatusOK, doJSONReq(t, router, http.MethodPatch, "/api/v1/expenses/"+expNoAcctResp.Data.ID, map[string]any{
			"category_id": expCat, "amount": 35000, "description": "Nominal baru", "expense_date": "2026-12-22",
		}, owner.Cookies, headers).Code)

		assert.Equal(t, http.StatusBadRequest, doJSONReq(t, router, http.MethodPatch, "/api/v1/expenses/"+expNoAcctResp.Data.ID, map[string]any{
			"category_id": expCat, "amount": 35000, "description": "Tambah akun", "expense_date": "2026-12-22", "cash_account_id": acctID,
		}, owner.Cookies, headers).Code)

		// Voided expense cannot be updated -> 422
		require.Equal(t, http.StatusOK, doJSONReq(t, router, http.MethodPost, "/api/v1/expenses/"+expResp.Data.ID+"/void", nil, owner.Cookies, headers).Code)
		assert.Equal(t, http.StatusUnprocessableEntity, doJSONReq(t, router, http.MethodPatch, "/api/v1/expenses/"+expResp.Data.ID, map[string]any{
			"category_id": expCat, "amount": 50000, "description": "After void", "expense_date": "2026-12-22",
		}, owner.Cookies, headers).Code)

		// Income WITH cash_account_id: amount change rejected (400), metadata update allowed (200)
		recInc := doJSONReq(t, router, http.MethodPost, "/api/v1/incomes", map[string]any{
			"category_id": incCat, "amount": 80000, "description": "Inc awal", "income_date": "2026-12-22", "cash_account_id": acctID,
		}, owner.Cookies, headers)
		require.Equal(t, http.StatusCreated, recInc.Code)
		var incResp struct{ Data struct{ ID string } }
		require.NoError(t, json.Unmarshal(recInc.Body.Bytes(), &incResp))

		assert.Equal(t, http.StatusBadRequest, doJSONReq(t, router, http.MethodPatch, "/api/v1/incomes/"+incResp.Data.ID, map[string]any{
			"category_id": incCat, "amount": 90000, "description": "Ubah nominal", "income_date": "2026-12-22",
		}, owner.Cookies, headers).Code)

		assert.Equal(t, http.StatusOK, doJSONReq(t, router, http.MethodPatch, "/api/v1/incomes/"+incResp.Data.ID, map[string]any{
			"category_id": incCat, "amount": 80000, "description": "Metadata baru", "income_date": "2026-12-22",
		}, owner.Cookies, headers).Code)

		// Final balance: 300.000 - 50.000 + 50.000 (void) + 80.000 = 380.000
		var bal int64
		require.NoError(t, db.QueryRow(`SELECT current_balance FROM cash_accounts WHERE id = ?`, acctID).Scan(&bal))
		assert.Equal(t, int64(380000), bal)
	})
}

func TestFinance_GetIncomeAndExpense_CashAccountID_And_Isolation(t *testing.T) {
	db, cfg, cleanup := testutil.OpenTestDB(t)
	defer cleanup()

	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	router := app.NewRouter(cfg, db, log)
	ownerA := testutil.RegisterOwner(t, router, "fget_a")
	ownerB := testutil.RegisterOwner(t, router, "fget_b")
	headersA := map[string]string{"X-Business-ID": ownerA.BusinessID}
	headersB := map[string]string{"X-Business-ID": ownerB.BusinessID}

	var expCatA, incCatA string
	require.NoError(t, db.QueryRow(`SELECT id FROM expense_categories WHERE business_id = ? LIMIT 1`, ownerA.BusinessID).Scan(&expCatA))
	require.NoError(t, db.QueryRow(`SELECT id FROM income_categories WHERE business_id = ? LIMIT 1`, ownerA.BusinessID).Scan(&incCatA))

	recAcct := doJSONReq(t, router, http.MethodPost, "/api/v1/cash-accounts", map[string]any{
		"name": "Kas GET Test", "account_type": "CASH", "opening_balance": 500000,
	}, ownerA.Cookies, headersA)
	require.Equal(t, http.StatusCreated, recAcct.Code)
	var acctResp struct{ Data struct{ ID string } }
	require.NoError(t, json.Unmarshal(recAcct.Body.Bytes(), &acctResp))
	acctID := acctResp.Data.ID

	// Create income with & without cash_account_id
	recIncWith := doJSONReq(t, router, http.MethodPost, "/api/v1/incomes", map[string]any{
		"category_id": incCatA, "amount": 50000, "description": "Inc with acct", "income_date": "2026-12-22", "cash_account_id": acctID,
	}, ownerA.Cookies, headersA)
	require.Equal(t, http.StatusCreated, recIncWith.Code)
	var incWithResp struct{ Data struct{ ID string } }
	require.NoError(t, json.Unmarshal(recIncWith.Body.Bytes(), &incWithResp))

	recIncNo := doJSONReq(t, router, http.MethodPost, "/api/v1/incomes", map[string]any{
		"category_id": incCatA, "amount": 25000, "description": "Inc without acct", "income_date": "2026-12-22",
	}, ownerA.Cookies, headersA)
	require.Equal(t, http.StatusCreated, recIncNo.Code)
	var incNoResp struct{ Data struct{ ID string } }
	require.NoError(t, json.Unmarshal(recIncNo.Body.Bytes(), &incNoResp))

	// Create expense with & without cash_account_id
	recExpWith := doJSONReq(t, router, http.MethodPost, "/api/v1/expenses", map[string]any{
		"category_id": expCatA, "amount": 40000, "description": "Exp with acct", "expense_date": "2026-12-22", "cash_account_id": acctID,
	}, ownerA.Cookies, headersA)
	require.Equal(t, http.StatusCreated, recExpWith.Code)
	var expWithResp struct{ Data struct{ ID string } }
	require.NoError(t, json.Unmarshal(recExpWith.Body.Bytes(), &expWithResp))

	recExpNo := doJSONReq(t, router, http.MethodPost, "/api/v1/expenses", map[string]any{
		"category_id": expCatA, "amount": 15000, "description": "Exp without acct", "expense_date": "2026-12-22",
	}, ownerA.Cookies, headersA)
	require.Equal(t, http.StatusCreated, recExpNo.Code)
	var expNoResp struct{ Data struct{ ID string } }
	require.NoError(t, json.Unmarshal(recExpNo.Body.Bytes(), &expNoResp))

	// Verify GET /incomes/{id} with cash_account_id and without (explicit null)
	getIncWith := doJSONReq(t, router, http.MethodGet, "/api/v1/incomes/"+incWithResp.Data.ID, nil, ownerA.Cookies, headersA)
	require.Equal(t, http.StatusOK, getIncWith.Code)
	var gIncWith struct {
		Data struct {
			CashAccountID *string `json:"cash_account_id"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(getIncWith.Body.Bytes(), &gIncWith))
	require.NotNil(t, gIncWith.Data.CashAccountID)
	assert.Equal(t, acctID, *gIncWith.Data.CashAccountID)

	getIncNo := doJSONReq(t, router, http.MethodGet, "/api/v1/incomes/"+incNoResp.Data.ID, nil, ownerA.Cookies, headersA)
	require.Equal(t, http.StatusOK, getIncNo.Code)
	assert.Contains(t, getIncNo.Body.String(), `"cash_account_id":null`)

	// Verify GET /expenses/{id} with cash_account_id and without (explicit null)
	getExpWith := doJSONReq(t, router, http.MethodGet, "/api/v1/expenses/"+expWithResp.Data.ID, nil, ownerA.Cookies, headersA)
	require.Equal(t, http.StatusOK, getExpWith.Code)
	var gExpWith struct {
		Data struct {
			CashAccountID *string `json:"cash_account_id"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(getExpWith.Body.Bytes(), &gExpWith))
	require.NotNil(t, gExpWith.Data.CashAccountID)
	assert.Equal(t, acctID, *gExpWith.Data.CashAccountID)

	getExpNo := doJSONReq(t, router, http.MethodGet, "/api/v1/expenses/"+expNoResp.Data.ID, nil, ownerA.Cookies, headersA)
	require.Equal(t, http.StatusOK, getExpNo.Code)
	assert.Contains(t, getExpNo.Body.String(), `"cash_account_id":null`)

	// Cross-business GET isolation -> 404
	assert.Equal(t, http.StatusNotFound, doJSONReq(t, router, http.MethodGet, "/api/v1/incomes/"+incWithResp.Data.ID, nil, ownerB.Cookies, headersB).Code)
	assert.Equal(t, http.StatusNotFound, doJSONReq(t, router, http.MethodGet, "/api/v1/expenses/"+expWithResp.Data.ID, nil, ownerB.Cookies, headersB).Code)
}
