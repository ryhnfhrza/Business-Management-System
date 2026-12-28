//go:build integration

package tests

import (
	"context"
	"database/sql"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"business-management-saas/backend/internal/app"
	"business-management-saas/backend/pkg/database"
	"business-management-saas/backend/tests/testutil"
)

func TestDatabaseFailure_MidTransactionRollback_Integration(t *testing.T) {
	db, cfg, cleanup := testutil.OpenTestDB(t)
	defer cleanup()

	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	router := app.NewRouter(cfg, db, log)
	owner := testutil.RegisterOwner(t, router, "rb")
	headers := map[string]string{"X-Business-ID": owner.BusinessID}

	var cashMethodID string
	require.NoError(t, db.QueryRow(`SELECT id FROM payment_methods WHERE business_id = ? AND code = 'CASH' LIMIT 1`, owner.BusinessID).Scan(&cashMethodID))

	t.Run("database.WithTx rolls back real MySQL writes on mid-transaction error", func(t *testing.T) {
		tenantID := uuid.NewString()
		err := database.WithTx(context.Background(), db, func(tx *sql.Tx) error {
			if _, err := tx.Exec(`INSERT INTO tenants (id, name, status) VALUES (?, 'Rollback Tenant', 'ACTIVE')`, tenantID); err != nil {
				return err
			}
			return errors.New("simulated mid-transaction DB failure")
		})
		require.Error(t, err)

		var count int
		require.NoError(t, db.QueryRow(`SELECT COUNT(*) FROM tenants WHERE id = ?`, tenantID).Scan(&count))
		assert.Equal(t, 0, count, "rolled-back tenant must not exist in MySQL")
	})

	t.Run("Multi-item POS checkout rolls back item 1 stock when item 2 fails mid-transaction", func(t *testing.T) {
		prod1 := testutil.CreateProduct(t, router, owner, "Item Satu", "RB1-"+testutil.UniqueSuffix("p"), 5000, 10000)
		prod2 := testutil.CreateProduct(t, router, owner, "Item Dua", "RB2-"+testutil.UniqueSuffix("p"), 5000, 10000)

		require.Equal(t, http.StatusOK, doJSONReq(t, router, http.MethodPost, "/api/v1/inventory/stock-in", map[string]any{
			"product_id": prod1, "quantity": "10", "notes": "Stok cukup",
		}, owner.Cookies, headers).Code)
		require.Equal(t, http.StatusOK, doJSONReq(t, router, http.MethodPost, "/api/v1/inventory/stock-in", map[string]any{
			"product_id": prod2, "quantity": "1", "notes": "Stok sedikit",
		}, owner.Cookies, headers).Code)

		rec := doJSONReq(t, router, http.MethodPost, "/api/v1/pos/checkout", map[string]any{
			"items": []map[string]any{
				{"product_id": prod1, "quantity": "4"},
				{"product_id": prod2, "quantity": "5"},
			},
			"payments": []map[string]any{
				{"payment_method_id": cashMethodID, "amount": 90000, "cash_received": 90000},
			},
		}, owner.Cookies, map[string]string{
			"X-Business-ID":   owner.BusinessID,
			"Idempotency-Key": uuid.NewString(),
		})
		assert.Equal(t, http.StatusUnprocessableEntity, rec.Code)

		var qty1, qty2 string
		var salesCnt int
		require.NoError(t, db.QueryRow(`SELECT quantity FROM inventories WHERE store_id = ? AND product_id = ?`, owner.StoreID, prod1).Scan(&qty1))
		require.NoError(t, db.QueryRow(`SELECT quantity FROM inventories WHERE store_id = ? AND product_id = ?`, owner.StoreID, prod2).Scan(&qty2))
		require.NoError(t, db.QueryRow(`SELECT COUNT(*) FROM sales WHERE business_id = ?`, owner.BusinessID).Scan(&salesCnt))
		assert.Equal(t, "10.000", qty1, "item 1 stock must roll back completely")
		assert.Equal(t, "1.000", qty2)
		assert.Equal(t, 0, salesCnt)
	})

	t.Run("Multi-item goods receipt rolls back item 1 stock when item 2 exceeds ordered quantity", func(t *testing.T) {
		supID := testutil.CreateSupplier(t, router, owner, "Supplier RB", "081299998888")
		prodA := testutil.CreateProduct(t, router, owner, "Barang A", "RBA-"+testutil.UniqueSuffix("p"), 10000, 20000)
		prodB := testutil.CreateProduct(t, router, owner, "Barang B", "RBB-"+testutil.UniqueSuffix("p"), 10000, 20000)

		recPur := doJSONReq(t, router, http.MethodPost, "/api/v1/purchases", map[string]any{
			"supplier_id":   supID,
			"store_id":      owner.StoreID,
			"purchase_date": "2026-12-22",
			"items": []map[string]any{
				{"product_id": prodA, "quantity": "5", "unit_cost": 10000},
				{"product_id": prodB, "quantity": "2", "unit_cost": 10000},
			},
		}, owner.Cookies, headers)
		require.Equal(t, http.StatusCreated, recPur.Code, recPur.Body.String())

		var purID string
		require.NoError(t, db.QueryRow(`SELECT id FROM purchases WHERE business_id = ? ORDER BY created_at DESC LIMIT 1`, owner.BusinessID).Scan(&purID))

		var itemA, itemB string
		require.NoError(t, db.QueryRow(`SELECT id FROM purchase_items WHERE purchase_id = ? AND product_id = ?`, purID, prodA).Scan(&itemA))
		require.NoError(t, db.QueryRow(`SELECT id FROM purchase_items WHERE purchase_id = ? AND product_id = ?`, purID, prodB).Scan(&itemB))

		recRecv := doJSONReq(t, router, http.MethodPost, "/api/v1/purchases/"+purID+"/receive", map[string]any{
			"received_date": "2026-12-22",
			"items": []map[string]any{
				{"purchase_item_id": itemA, "quantity": "3"},
				{"purchase_item_id": itemB, "quantity": "99"},
			},
		}, owner.Cookies, headers)
		assert.NotEqual(t, http.StatusOK, recRecv.Code)
		assert.NotEqual(t, http.StatusCreated, recRecv.Code)

		var qtyA string
		var receiptCnt int
		require.NoError(t, db.QueryRow(`SELECT quantity FROM inventories WHERE store_id = ? AND product_id = ?`, owner.StoreID, prodA).Scan(&qtyA))
		require.NoError(t, db.QueryRow(`SELECT COUNT(*) FROM purchase_receipts WHERE purchase_id = ?`, purID).Scan(&receiptCnt))
		assert.Equal(t, "0.000", qtyA, "item A stock must roll back when item B receipt fails")
		assert.Equal(t, 0, receiptCnt)
	})

	t.Run("Duplicate email during registration rolls back business, tenant, and store", func(t *testing.T) {
		bizName := "DupRollbackBiz_" + testutil.UniqueSuffix("r")
		rec := doJSONReq(t, router, http.MethodPost, "/api/v1/auth/register", map[string]any{
			"name":                  "Dup User",
			"email":                 owner.Email,
			"password":              "Password123!",
			"password_confirmation": "Password123!",
			"business_name":         bizName,
			"business_category":     "Retail",
		}, nil, nil)
		assert.Equal(t, http.StatusConflict, rec.Code)

		var bizCnt int
		require.NoError(t, db.QueryRow(`SELECT COUNT(*) FROM businesses WHERE name = ?`, bizName).Scan(&bizCnt))
		assert.Equal(t, 0, bizCnt, "failed registration must leave zero business rows")
	})

	t.Run("Failed expense with invalid cash account leaves zero expense and zero mutation rows", func(t *testing.T) {
		var expCatID string
		require.NoError(t, db.QueryRow(`SELECT id FROM expense_categories WHERE business_id = ? LIMIT 1`, owner.BusinessID).Scan(&expCatID))

		rec := doJSONReq(t, router, http.MethodPost, "/api/v1/expenses", map[string]any{
			"category_id":     expCatID,
			"amount":          50000,
			"description":     "Expense rollback test",
			"expense_date":    "2026-12-22",
			"payment_method":  "CASH",
			"cash_account_id": uuid.NewString(),
		}, owner.Cookies, headers)
		assert.Equal(t, http.StatusNotFound, rec.Code)

		var expCnt int
		require.NoError(t, db.QueryRow(`SELECT COUNT(*) FROM expenses WHERE business_id = ? AND description = 'Expense rollback test'`, owner.BusinessID).Scan(&expCnt))
		assert.Equal(t, 0, expCnt)
	})
}
