# Phase CI-1/2/3/3A — GitHub Actions Failure Investigation & Fix Report

**Branch Perbaikan:** `fix/ci-timezone-today-tests`  
**Base Commit (`main`):** `6667cc5` (`chore(release): merge develop (finance store scope & performance baseline)`)  
**Failed CI Run:** `52572941244` (`develop` commit `d524bf9`, job `Backend Integration Tests` -> step `Run Go integration tests`)

---

## 1. Root Cause Analysis

1. **Perilaku Production (`backend/internal/report/period.go` & `backend/internal/inventory/service.go`):**
   - `ResolvePeriod` memuat `biz.Timezone` (default `Asia/Jakarta`, `UTC+7`), mengonversi `nowUTC.In(loc)`, dan menghitung `today` berdasarkan tanggal kalender bisnis.
   - `inventory/service.go` (`ListMovements`) juga memuat `biz.Timezone` dan mem-parsing parameter `start_date` / `end_date` menggunakan `time.ParseInLocation("2006-01-02", ..., loc)`.
   - Implementasi production sudah konsisten menggunakan timezone bisnis dan tidak diubah.
2. **Bug pada Integration Test:**
   - `dashboard_store_scope_integration_test.go`, `finance_store_scope_integration_test.go`, dan `phase4_integration_test.go` sebelumnya menggunakan `time.Now().UTC().Format("2006-01-02")` untuk tanggal fixture atau filter query (`income_date`, `expense_date`, `start_date`, `end_date`).
   - Saat dijalankan pada rentang `17:00–23:59 UTC` (`00:00–06:59 WIB`, termasuk saat push `d524bf9` pukul `00:17 WIB` / `17:17 UTC`), tanggal UTC masih tertinggal satu hari dari tanggal kalender `Asia/Jakarta`. Akibatnya, `period=today` maupun `ListMovements` tidak menemukan data yang dibuat pada hari berjalan.

---

## 2. Bukti Reproduksi

- Sebelum perbaikan, menjalankan test pada `2026-12-30 00:26–00:30 WIB` (`17:26–17:30 UTC`) terhadap `business_management_test` menghasilkan:
  - `TestDashboardStoreScopeAndDataIntegrity`: **FAIL** (`other_income` & `total_expenses` bernilai `0`).
  - `TestFinanceStoreScopeAndCashAccountIntegrity`: **FAIL** pada `GET /api/v1/reports/expenses?period=today` (`total_count: 0`, `total_amount: 0`).
  - `TestPhase4_Inventory_StockInOutAdjust_Concurrency_RBAC`: **FAIL** pada `GET /api/v1/inventory/movements?start_date=...&end_date=...` (filter tanggal UTC tertinggal 1 hari dari timestamp pergerakan stok dalam `Asia/Jakarta`).

---

## 3. Audit Terarah Penggunaan Tanggal di `backend/tests/`

1. **Business calendar date (terdampak & diperbaiki):**
   - `backend/tests/dashboard_store_scope_integration_test.go` — menambahkan helper `businessTodayDate(t *testing.T, timezone string)` (`t.Helper()`, `time.LoadLocation(timezone)` dengan `require.NoError(t, err, ...)` agar gagal eksplisit bila tzdata tidak valid), digunakan untuk `today`.
   - `backend/tests/finance_store_scope_integration_test.go` — menggunakan `businessTodayDate(t, "Asia/Jakarta")` (dan menghapus import `time` yang tidak terpakai).
   - `backend/tests/phase4_integration_test.go:156` — mengganti `time.Now().UTC().Format("2006-01-02")` dengan `businessTodayDate(t, "Asia/Jakarta")` untuk parameter `start_date` dan `end_date`.
2. **Business calendar date (sudah aman WIB, tidak diubah):**
   - `phase6_integration_test.go:54`, `phase8_integration_test.go:52`, `phase9_integration_test.go:75`, `phase10_integration_test.go:89`, `enterprise_integration_test.go:85,111,121` sudah menggunakan `time.Now().UTC().Add(7 * time.Hour)`.
3. **UTC timestamp (tetap UTC, tidak diubah):**
   - `phase2_integration_test.go:218` (`UPDATE sessions SET expires_at = ?`).
4. **Tidak terpengaruh:**
   - `security_priority3_integration_test.go:71` (`shift_date` tidak di-query dengan `period=today`), `security_priority1_integration_test.go` (hanya `sales` UTC `created_at`), `db_rollback_integration_test.go:151` & `finance_cash_account_integration_test.go` (tanggal statis `"2026-12-22"`).

---

## 4. Regression Unit Test

- [period_test.go](../../backend/internal/report/period_test.go): menambahkan `TestResolvePeriod_Today_UTCCrossMidnight_AsiaJakarta` dengan fixed input `2026-12-29T17:17:00Z` -> memverifikasi `StartDate="2026-12-30"`, `EndDate="2026-12-30"`, `StartUTC=2026-12-29T17:00:00Z`, `EndUTC=2026-12-30T16:59:59.999Z`.

*(Tidak ada perubahan business logic production, schema database, maupun migration.)*

---

## 5. Hasil Verifikasi Akhir (Setelah Edit Terakhir, Database `business_management_test`)

| # | Gate | Hasil | Detail |
|---|---|---|---|
| 1 | `gofmt -l` (4 file Go berubah) | **PASS** | `GOFMT_OK` |
| 2 | `go vet ./...` | **PASS** | Exit code 0 |
| 3 | `go test -count=1 ./...` | **PASS** | Seluruh package Go lulus, termasuk `internal/report` |
| 4 | Targeted Integration Tests | **PASS** | `TestDashboardStoreScopeAndDataIntegrity`, `TestFinanceStoreScopeAndCashAccountIntegrity`, `TestPhase4_Inventory_StockInOutAdjust_Concurrency_RBAC` (`30.813s` pada ~`00:32 WIB`) |
| 5 | Full Integration Test Suite | **PASS** | `go test -tags=integration -count=1 ./tests/...` (`35.848s` + `testutil` `2.260s`) |
| 6 | `govulncheck ./...` | **PASS** | `No vulnerabilities found.` |
| 7 | Frontend `npm run test` | **PASS** | `19` files, `43` tests |
| 8 | Frontend `npm run build` | **PASS** | `vite build` (`9.18s`) |
| 9 | Frontend `npm audit` | **PASS** | `found 0 vulnerabilities` |
| 10 | Gitleaks (`13` commits) | **PASS** | `no leaks found` |
| 11 | Semgrep (`p/golang` pada 4 file Go berubah) | **PASS** | `42` rules, `0` findings |
