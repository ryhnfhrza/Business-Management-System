//go:build integration

package tests

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"business-management-saas/backend/internal/app"
	"business-management-saas/backend/pkg/response"
	"business-management-saas/backend/tests/testutil"
	"io"
	"log/slog"
)

func setupIsolatedServer(t *testing.T) (http.Handler, *testutil.OwnerFixture, func()) {
	t.Helper()
	db, cfg, cleanup := testutil.OpenTestDB(t)
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	router := app.NewRouter(cfg, db, log)
	owner := testutil.RegisterOwner(t, router, "comp")
	return router, &owner, cleanup
}

func assertNoSensitiveLeak(t *testing.T, rawBody string) {
	t.Helper()
	lower := strings.ToLower(rawBody)
	assert.NotContains(t, lower, "select ")
	assert.NotContains(t, lower, "insert into")
	assert.NotContains(t, lower, "goroutine ")
	assert.NotContains(t, lower, "error 1062")
	assert.NotContains(t, lower, "kasir_test")
}

func TestAPIErrorContract_Consistency_Integration(t *testing.T) {
	router, ownerA, cleanup := setupIsolatedServer(t)
	defer cleanup()
	ownerB := testutil.RegisterOwner(t, router, "comp_b")
	headersA := map[string]string{"X-Business-ID": ownerA.BusinessID}

	t.Run("401 UNAUTHORIZED when unauthenticated", func(t *testing.T) {
		rec := doJSONReq(t, router, http.MethodGet, "/api/v1/products", nil, nil, headersA)
		assert.Equal(t, http.StatusUnauthorized, rec.Code)
		var eb response.ErrorBody
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &eb))
		assert.False(t, eb.Success)
		assert.Equal(t, "UNAUTHORIZED", eb.Error.Code)
		assertNoSensitiveLeak(t, rec.Body.String())
	})

	t.Run("400 VALIDATION_ERROR on invalid payload", func(t *testing.T) {
		rec := doJSONReq(t, router, http.MethodPost, "/api/v1/products", map[string]any{
			"name":          "",
			"selling_price": -100,
		}, ownerA.Cookies, headersA)
		assert.Equal(t, http.StatusBadRequest, rec.Code)
		var eb response.ErrorBody
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &eb))
		assert.False(t, eb.Success)
		assert.Equal(t, "VALIDATION_ERROR", eb.Error.Code)
		assertNoSensitiveLeak(t, rec.Body.String())
	})

	t.Run("403 BUSINESS_ACCESS_DENIED on cross-tenant access", func(t *testing.T) {
		rec := doJSONReq(t, router, http.MethodGet, "/api/v1/products", nil, ownerA.Cookies, map[string]string{
			"X-Business-ID": ownerB.BusinessID,
		})
		assert.Equal(t, http.StatusForbidden, rec.Code)
		var eb response.ErrorBody
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &eb))
		assert.False(t, eb.Success)
		assert.Equal(t, "BUSINESS_ACCESS_DENIED", eb.Error.Code)
		assertNoSensitiveLeak(t, rec.Body.String())
	})

	t.Run("404 RESOURCE_NOT_FOUND on non-existent or cross-tenant resource ID", func(t *testing.T) {
		prodB := testutil.CreateProduct(t, router, ownerB, "Produk B", "SKU-B-404", 5000, 10000)
		rec := doJSONReq(t, router, http.MethodGet, "/api/v1/products/"+prodB, nil, ownerA.Cookies, headersA)
		assert.Equal(t, http.StatusNotFound, rec.Code)
		var eb response.ErrorBody
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &eb))
		assert.False(t, eb.Success)
		assert.Equal(t, "RESOURCE_NOT_FOUND", eb.Error.Code)
		assertNoSensitiveLeak(t, rec.Body.String())
	})

	t.Run("409 DUPLICATE_RESOURCE on duplicate SKU within same business", func(t *testing.T) {
		sku := "DUP-" + testutil.UniqueSuffix("sku")
		testutil.CreateProduct(t, router, *ownerA, "Produk 1", sku, 5000, 10000)
		rec := doJSONReq(t, router, http.MethodPost, "/api/v1/products", map[string]any{
			"name":           "Produk 2",
			"sku":            sku,
			"purchase_price": 5000,
			"selling_price":  12000,
			"unit":           "pcs",
			"status":         "ACTIVE",
		}, ownerA.Cookies, headersA)
		assert.Equal(t, http.StatusConflict, rec.Code)
		var eb response.ErrorBody
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &eb))
		assert.False(t, eb.Success)
		assert.Equal(t, "DUPLICATE_SKU", eb.Error.Code)
		assertNoSensitiveLeak(t, rec.Body.String())
	})
}

func TestDatabaseVerification_AtomicRollbackAndFinancialConsistency(t *testing.T) {
	db, cfg, cleanup := testutil.OpenTestDB(t)
	defer cleanup()

	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	router := app.NewRouter(cfg, db, log)
	owner := testutil.RegisterOwner(t, router, "dbver")
	headers := map[string]string{"X-Business-ID": owner.BusinessID}

	// 1. Verify atomic registration records in DB
	var userCount, bizCount, storeCount, roleCount int
	require.NoError(t, db.QueryRow(`SELECT COUNT(*) FROM users WHERE id = ?`, owner.UserID).Scan(&userCount))
	require.NoError(t, db.QueryRow(`SELECT COUNT(*) FROM businesses WHERE id = ?`, owner.BusinessID).Scan(&bizCount))
	require.NoError(t, db.QueryRow(`SELECT COUNT(*) FROM stores WHERE business_id = ? AND is_primary = TRUE`, owner.BusinessID).Scan(&storeCount))
	require.NoError(t, db.QueryRow(`SELECT COUNT(*) FROM roles WHERE business_id = ?`, owner.BusinessID).Scan(&roleCount))
	assert.Equal(t, 1, userCount)
	assert.Equal(t, 1, bizCount)
	assert.Equal(t, 1, storeCount)
	assert.GreaterOrEqual(t, roleCount, 2)

	// 2. Product creation initializes inventory = 0.000
	prodID := testutil.CreateProduct(t, router, owner, "Kopi Arabika", "SKU-"+testutil.UniqueSuffix("k"), 15000, 25000)
	var initQty string
	require.NoError(t, db.QueryRow(`SELECT quantity FROM inventories WHERE store_id = ? AND product_id = ?`, owner.StoreID, prodID).Scan(&initQty))
	assert.Equal(t, "0.000", initQty)

	// 3. Stock-In + Failed Stock-Out rollback check
	require.Equal(t, http.StatusOK, doJSONReq(t, router, http.MethodPost, "/api/v1/inventory/stock-in", map[string]any{
		"product_id": prodID,
		"quantity":   "5",
		"notes":      "Stok awal",
	}, owner.Cookies, headers).Code)

	recFailOut := doJSONReq(t, router, http.MethodPost, "/api/v1/inventory/stock-out", map[string]any{
		"product_id": prodID,
		"quantity":   "10",
		"notes":      "Melebihi stok",
	}, owner.Cookies, headers)
	assert.Equal(t, http.StatusUnprocessableEntity, recFailOut.Code)

	var afterFailQty string
	var moveCount int
	require.NoError(t, db.QueryRow(`SELECT quantity FROM inventories WHERE store_id = ? AND product_id = ?`, owner.StoreID, prodID).Scan(&afterFailQty))
	require.NoError(t, db.QueryRow(`SELECT COUNT(*) FROM stock_movements WHERE business_id = ? AND product_id = ?`, owner.BusinessID, prodID).Scan(&moveCount))
	assert.Equal(t, "5.000", afterFailQty)
	assert.Equal(t, 1, moveCount)

	// 4. Failed checkout rollback check (no sale, no payment, no stock change)
	var cashMethodID string
	require.NoError(t, db.QueryRow(`SELECT id FROM payment_methods WHERE business_id = ? AND code = 'CASH' LIMIT 1`, owner.BusinessID).Scan(&cashMethodID))

	recFailSale := doJSONReq(t, router, http.MethodPost, "/api/v1/pos/checkout", map[string]any{
		"items": []map[string]any{{"product_id": prodID, "quantity": "99"}},
		"payments": []map[string]any{
			{"payment_method_id": cashMethodID, "amount": 2475000, "cash_received": 2475000},
		},
	}, owner.Cookies, map[string]string{
		"X-Business-ID":   owner.BusinessID,
		"Idempotency-Key": uuid.NewString(),
	})
	assert.Equal(t, http.StatusUnprocessableEntity, recFailSale.Code)

	var salesCnt, payCnt int
	require.NoError(t, db.QueryRow(`SELECT COUNT(*) FROM sales WHERE business_id = ?`, owner.BusinessID).Scan(&salesCnt))
	require.NoError(t, db.QueryRow(`SELECT COUNT(*) FROM payments WHERE business_id = ?`, owner.BusinessID).Scan(&payCnt))
	assert.Equal(t, 0, salesCnt)
	assert.Equal(t, 0, payCnt)

	// 5. Valid checkout -> verify sales, payments, inventory, stock_movements, and NO double counting in incomes
	recOK := doJSONReq(t, router, http.MethodPost, "/api/v1/pos/checkout", map[string]any{
		"items": []map[string]any{{"product_id": prodID, "quantity": "2"}},
		"payments": []map[string]any{
			{"payment_method_id": cashMethodID, "amount": 50000, "cash_received": 100000},
		},
	}, owner.Cookies, map[string]string{
		"X-Business-ID":   owner.BusinessID,
		"Idempotency-Key": uuid.NewString(),
	})
	require.Equal(t, http.StatusCreated, recOK.Code, recOK.Body.String())

	var afterSaleQty string
	var incomeCnt int
	require.NoError(t, db.QueryRow(`SELECT quantity FROM inventories WHERE store_id = ? AND product_id = ?`, owner.StoreID, prodID).Scan(&afterSaleQty))
	require.NoError(t, db.QueryRow(`SELECT COUNT(*) FROM incomes WHERE business_id = ?`, owner.BusinessID).Scan(&incomeCnt))
	assert.Equal(t, "3.000", afterSaleQty)
	assert.Equal(t, 0, incomeCnt, "POS checkout must not duplicate revenue into incomes table")
}

func TestConcurrency_IsolatedStock_DocNumber_And_Void(t *testing.T) {
	db, cfg, cleanup := testutil.OpenTestDB(t)
	defer cleanup()

	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	router := app.NewRouter(cfg, db, log)
	owner := testutil.RegisterOwner(t, router, "conc")
	headers := map[string]string{"X-Business-ID": owner.BusinessID}

	var cashMethodID string
	require.NoError(t, db.QueryRow(`SELECT id FROM payment_methods WHERE business_id = ? AND code = 'CASH' LIMIT 1`, owner.BusinessID).Scan(&cashMethodID))

	t.Run("Concurrent checkout on limited stock prevents overselling", func(t *testing.T) {
		prodID := testutil.CreateProduct(t, router, owner, "Limited Item", "LIM-"+testutil.UniqueSuffix("p"), 5000, 10000)
		require.Equal(t, http.StatusOK, doJSONReq(t, router, http.MethodPost, "/api/v1/inventory/stock-in", map[string]any{
			"product_id": prodID,
			"quantity":   "4",
			"notes":      "Stok terbatas",
		}, owner.Cookies, headers).Code)

		var wg sync.WaitGroup
		codes := make([]int, 2)
		for i := 0; i < 2; i++ {
			wg.Add(1)
			go func(idx int) {
				defer wg.Done()
				rec := doJSONReq(t, router, http.MethodPost, "/api/v1/pos/checkout", map[string]any{
					"items":    []map[string]any{{"product_id": prodID, "quantity": "3"}},
					"payments": []map[string]any{{"payment_method_id": cashMethodID, "amount": 30000, "cash_received": 30000}},
				}, owner.Cookies, map[string]string{
					"X-Business-ID":   owner.BusinessID,
					"Idempotency-Key": uuid.NewString(),
				})
				codes[idx] = rec.Code
			}(i)
		}
		wg.Wait()

		successCount := 0
		failCount := 0
		for _, c := range codes {
			if c == http.StatusCreated {
				successCount++
			} else if c == http.StatusUnprocessableEntity {
				failCount++
			}
		}
		assert.Equal(t, 1, successCount)
		assert.Equal(t, 1, failCount)

		var finalQty string
		require.NoError(t, db.QueryRow(`SELECT quantity FROM inventories WHERE store_id = ? AND product_id = ?`, owner.StoreID, prodID).Scan(&finalQty))
		assert.Equal(t, "1.000", finalQty)
	})

	t.Run("Concurrent checkouts generate unique document numbers", func(t *testing.T) {
		prodID := testutil.CreateProduct(t, router, owner, "DocNum Item", "DOC-"+testutil.UniqueSuffix("p"), 5000, 10000)
		require.Equal(t, http.StatusOK, doJSONReq(t, router, http.MethodPost, "/api/v1/inventory/stock-in", map[string]any{
			"product_id": prodID,
			"quantity":   "20",
			"notes":      "Stok cukup",
		}, owner.Cookies, headers).Code)

		const n = 5
		var wg sync.WaitGroup
		trxNums := make([]string, n)
		for i := 0; i < n; i++ {
			wg.Add(1)
			go func(idx int) {
				defer wg.Done()
				rec := doJSONReq(t, router, http.MethodPost, "/api/v1/pos/checkout", map[string]any{
					"items":    []map[string]any{{"product_id": prodID, "quantity": "1"}},
					"payments": []map[string]any{{"payment_method_id": cashMethodID, "amount": 10000, "cash_received": 10000}},
				}, owner.Cookies, map[string]string{
					"X-Business-ID":   owner.BusinessID,
					"Idempotency-Key": uuid.NewString(),
				})
				require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
				var res struct {
					Data struct {
						TransactionNumber string `json:"transaction_number"`
					} `json:"data"`
				}
				require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &res))
				trxNums[idx] = res.Data.TransactionNumber
			}(i)
		}
		wg.Wait()

		seen := map[string]bool{}
		for _, num := range trxNums {
			require.NotEmpty(t, num)
			assert.False(t, seen[num], fmt.Sprintf("duplicate transaction_number: %s", num))
			seen[num] = true
		}
	})

	t.Run("Concurrent void on same sale never double-restocks", func(t *testing.T) {
		prodID := testutil.CreateProduct(t, router, owner, "Void Item", "VOID-"+testutil.UniqueSuffix("p"), 5000, 10000)
		require.Equal(t, http.StatusOK, doJSONReq(t, router, http.MethodPost, "/api/v1/inventory/stock-in", map[string]any{
			"product_id": prodID,
			"quantity":   "10",
			"notes":      "Stok awal void",
		}, owner.Cookies, headers).Code)

		recSale := doJSONReq(t, router, http.MethodPost, "/api/v1/pos/checkout", map[string]any{
			"items":    []map[string]any{{"product_id": prodID, "quantity": "3"}},
			"payments": []map[string]any{{"payment_method_id": cashMethodID, "amount": 30000, "cash_received": 30000}},
		}, owner.Cookies, map[string]string{
			"X-Business-ID":   owner.BusinessID,
			"Idempotency-Key": uuid.NewString(),
		})
		require.Equal(t, http.StatusCreated, recSale.Code)

		var saleResp struct {
			Data struct {
				ID    string `json:"id"`
				Items []struct {
					ID string `json:"id"`
				} `json:"items"`
			} `json:"data"`
		}
		require.NoError(t, json.Unmarshal(recSale.Body.Bytes(), &saleResp))

		var wg sync.WaitGroup
		voidCodes := make([]int, 2)
		for i := 0; i < 2; i++ {
			wg.Add(1)
			go func(idx int) {
				defer wg.Done()
				rec := doJSONReq(t, router, http.MethodPost, "/api/v1/transactions/"+saleResp.Data.ID+"/void", map[string]any{
					"reason": "Salah input kasir",
					"items": []map[string]any{
						{"sale_item_id": saleResp.Data.Items[0].ID, "restock": true},
					},
				}, owner.Cookies, headers)
				voidCodes[idx] = rec.Code
			}(i)
		}
		wg.Wait()

		okVoid := 0
		for _, c := range voidCodes {
			if c == http.StatusOK {
				okVoid++
			}
		}
		assert.Equal(t, 1, okVoid, "only one concurrent void should succeed")

		var finalQty string
		require.NoError(t, db.QueryRow(`SELECT quantity FROM inventories WHERE store_id = ? AND product_id = ?`, owner.StoreID, prodID).Scan(&finalQty))
		assert.Equal(t, "10.000", finalQty, "stock must be restocked exactly once")
	})
}
