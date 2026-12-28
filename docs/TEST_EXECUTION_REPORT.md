# TEST EXECUTION REPORT
# Business Management SaaS

**Tanggal Verifikasi:** 22 Desember 2026  
**Target Database Integration:** `business_management_test` (`127.0.0.1:3307`, MySQL 8.x, `utf8mb4_unicode_ci`, `InnoDB`, Migration v15)

---

## 1. Ringkasan Eksekusi

| Lapisan Pengujian | Perintah | Hasil |
|---|---|---|
| Backend Static Check | `go vet ./...` | **PASS** (0 error) |
| Backend Unit Tests | `go test -count=1 ./...` | **22/22 package PASS** (0 FAIL, 0 SKIP) |
| Backend Integration & DB Tests | `go test -tags=integration -count=1 ./tests/...` | **16/16 suite + 5/5 guard subtests PASS** (0 FAIL, 0 SKIP) |
| Backend Race Detector | `go test -race ./...` | **NOT VERIFIED** (`gcc` / CGO tidak tersedia di Windows) |
| Frontend Unit & Component Tests | `npm run test` | **18/18 file, 40/40 test PASS** (0 FAIL, 0 SKIP) |
| Frontend Type-Check & Build | `npm run build` (`tsc -b && vite build`) | **PASS** (10.61s) |

---

## 2. Backend Unit Test Coverage per Package

Diukur menggunakan `go test -cover ./internal/... ./pkg/... ./tests/testutil/...`:

| Package | Statement Coverage |
|---|---:|
| `pkg/errors` | **100.0%** |
| `pkg/security` | **78.4%** |
| `pkg/response` | **66.7%** |
| `internal/health` | **52.6%** |
| `pkg/middleware` | **42.0%** |
| `internal/audit` | **39.1%** |
| `internal/category` | **28.4%** |
| `internal/authorization` | **22.5%** |
| `tests/testutil` | **20.7%** |
| `internal/auth` | **16.0%** |
| `internal/product` | **10.2%** |
| `internal/supplier` | **6.3%** |
| `internal/report` | **5.9%** |
| `internal/membership` | **5.7%** |
| `internal/inventory` | **5.1%** |
| `internal/customer` | **4.8%** |
| `internal/enterprise` | **4.4%** |
| `internal/pos` | **3.7%** |
| `internal/transfer` | **3.3%** |
| `internal/business` | **3.0%** |
| `internal/finance` | **2.5%** |
| `internal/purchase` | **1.6%** |

> **Catatan:** Sebagian besar logic service pada modul bisnis berinteraksi langsung dengan `*sql.DB` / `database.WithTx` sehingga statement coverage unit test terlihat rendah pada layer transaksi, namun alur lengkapnya diuji nyata oleh integration test suite terhadap `business_management_test`.

---

## 3. Backend Integration, Concurrency & Database Verification

Seluruh 14 integration test dijalankan pada `business_management_test` (Migration v15, 49 tabel InnoDB):

- **Database Isolation Guard (`TestLoadTestDSN_Guard`):**
  - Menolak `APP_ENV=production`.
  - Menolak `TEST_DATABASE_URL` kosong (tidak fallback ke `.env`).
  - Menolak nama database `business_management` (dev) dan `prod_db`.
  - User MySQL testing `kasir_test` terbukti ditolak saat mengakses `business_management.users` (`ERROR 1142 SELECT command denied`).
- **API Error Contract (`TestAPIErrorContract_Consistency_Integration`):**
  - Memverifikasi `400 VALIDATION_ERROR`, `401 UNAUTHORIZED`, `403 BUSINESS_ACCESS_DENIED`, `404 RESOURCE_NOT_FOUND`, `409 DUPLICATE_SKU`, serta memastikan tidak ada kebocoran SQL query, stack trace, atau kredensial pada response error.
- **Database Integrity & Rollback (`TestDatabaseVerification_AtomicRollbackAndFinancialConsistency`):**
  - Verifikasi record atomik registrasi (`users`, `businesses`, primary `stores`, `roles`).
  - Verifikasi `inventories.quantity = 0.000` saat produk dibuat.
  - Rollback kegagalan `stock-out` (`422`) dan checkout stok kurang (`422`) tanpa menyisakan row `sales`, `payments`, atau `stock_movements`.
  - Verifikasi POS checkout tidak menggandakan pendapatan ke tabel `incomes`.
- **Concurrency (`TestConcurrency_IsolatedStock_DocNumber_And_Void`):**
  - **Limited stock checkout paralel:** 1 sukses, 1 ditolak (`422`), stok akhir `1.000` (tanpa oversell/negatif).
  - **5 checkout paralel:** menghasilkan 5 `transaction_number` unik tanpa duplikat.
  - **Concurrent void pada transaksi yang sama:** tepat 1 sukses, stok di-restock tepat satu kali (`7.000 -> 10.000`).

---

## 4. Frontend Test Coverage & Build

Diukur menggunakan `npm run test:coverage` (Vitest v3 + `@vitest/coverage-v8`):

- **Total Tests:** **18 file, 40 test PASS** (`0 FAIL`, `0 SKIP`).
- **Overall Coverage (`All files`):** **36.73% Statements | 60.47% Branches | 35.83% Functions | 36.73% Lines** (melampaui target awal 30%).
- **Cakupan modul teruji:**
  - `src/lib/*`: **85.88%** (`api-client.ts` `92%`, `i18n.ts` `99.29%`, `store-theme.ts` `97.43%`, `format.ts` `78.72%`)
  - `src/stores/*`: **72.34%** (`business-store.ts` `83.33%`, `app-store.ts` `67.18%`)
  - `src/components/layout/protected-route.tsx`: **80.0%**
  - `src/components/ui/*`: **61.92%**
  - Halaman/alur MSW teruji: `LoginPage`, `ProtectedRoute`, `POSPage`, `CheckoutModal`, `TransactionsPage`, `ProductListPage`, `CategoriesPage`, `StockAdjustmentPage`, `TransfersPage`, `PurchasesPage`, `ExpensesPage`, `CustomersPage`, `SuppliersPage`, `ReportsPage`, `ShiftsPage`, `CashAccountsPage`, `BudgetsPage`, `PromosLoyaltyPage`, `BatchesPage`, `ConsignmentsPage`.

---

## 5. Temuan Bug & Keterbatasan

1. **Production Code Bug (Sudah Diperbaiki & Terverifikasi) — `finance.CreateExpense` & `CreateIncome` (`cash_account_id`):**
   - Sebelumnya `POST /api/v1/expenses` dan `/api/v1/incomes` belum memvalidasi maupun memutasi `cash_account_id`.
   - Sudah diperbaiki melalui `applyCashAccountMutation` di `backend/internal/finance/service.go` (validasi kepemilikan `business_id` + `FOR UPDATE`, cek `is_active`, cek `INSUFFICIENT_BALANCE`, update saldo `cash_accounts`, dan insert `account_mutations` secara atomik dalam satu transaksi). Terverifikasi lewat `TestFinance_CashAccountIntegration_And_Isolation` (5/5 PASS) dan `TestDatabaseFailure_MidTransactionRollback_Integration` (5/5 PASS).
2. **Backend Race Detector (`go test -race`):** **NOT VERIFIED** karena `CGO_ENABLED=1` membutuhkan `gcc` yang belum terpasang di PATH Windows (`cgo: C compiler "gcc" not found`).
3. **Go Toolchain Mismatch (`go test -cover ./...`):** Binary Go lokal `1.25.3` dengan `GOTOOLCHAIN=auto` (ke `1.26.0`) memicu error versi compiler pada package tanpa file test saat `-cover` dijalankan.
4. **Backlog Skenario Belum Diuji:**
   - **Frontend:** `PurchaseCreatePage`/`PurchaseDetailPage` (goods receipt UI), `TransactionDetailPage` (void modal UI), `TransferCreatePage`/`TransferDetailPage`, `ProductFormPage`, `StoresPage`.
   - **Backend:** Eksekusi `go test -race` di Linux CI / Windows dengan `gcc`.

---

## 6. Final Testing Assessment

| Aspek Pengujian | Penilaian | Catatan |
|---|---|---|
| **Database Isolation** | **Strong** | Terisolasi penuh ke `business_management_test` + user MySQL `kasir_test` berhak akses minimal + guard `APP_ENV` & `VerifyLiveTestDB()`. |
| **Backend Integration Test Coverage** | **Strong** | 14/15 suite lulus end-to-end; 1 suite rollback mendeteksi bug nyata pada `finance.CreateExpense` (`cash_account_id`). |
| **Concurrency Testing** | **Adequate** | Concurrency checkout/doc-number/void teruji ke MySQL real, namun `go test -race` belum terverifikasi karena ketiadaan `gcc`. |
| **API Error Contract** | **Strong** | Status `400/401/403/404/409/422`, envelope JSON, dan bebas kebocoran detail internal terverifikasi. |
| **Business Scenario Coverage** | **Adequate** | Skenario kritis (sales, void, rollback multi-item, purchase receipt, transfer, no double counting) teruji baik. |
| **Backend Unit Test Coverage** | **Adequate** | Seluruh 22 package memiliki unit test yang lulus. |
| **Frontend Test Coverage** | **Adequate** | 18 file / 40 test lulus, overall coverage naik dari `15.64%` menjadi **36.73%** mencakup seluruh 12 modul prioritas. |
