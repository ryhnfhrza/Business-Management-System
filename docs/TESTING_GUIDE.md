# TESTING GUIDE
# Business Management SaaS

Panduan ini menjelaskan arsitektur pengujian, isolasi database testing, cara menjalankan unit test, integration test, frontend test, serta penanganan error umum.

---

## 1. Testing Architecture

Pengujian proyek terbagi menjadi tiga lapisan utama:

1. **Backend Unit Tests (`backend/internal/*_test.go`, `backend/pkg/*_test.go`, `backend/tests/testutil/*_test.go`)**
   - Menguji validasi input, exact arithmetic (Rupiah `int64` & `shopspring/decimal`), RBAC permission mapping, error envelope, security hashing, dan handler/service tanpa koneksi MySQL.
2. **Backend Integration Tests (`backend/tests/*_integration_test.go`, build tag `integration`)**
   - Menguji alur HTTP end-to-end melalui `chi` router, middleware autentikasi/CSRF/RBAC, service, repository, dan database **MySQL 8.x khusus testing (`business_management_test`)**.
   - Memverifikasi HTTP response, API error contract, database state, rollback transaksi, isolasi tenant/cabang, serta concurrency (overselling, document counter, double-void).
3. **Frontend Unit & Component Tests (`frontend/src/**/*.test.{ts,tsx}`)**
   - Menggunakan **Vitest**, **React Testing Library**, **jsdom**, dan **Mock Service Worker (MSW)** untuk menguji formatter, API client interceptors, Zustand stores, validasi form (React Hook Form + Zod), serta integrasi UI dengan kontrak API backend yang disimulasikan.

---

## 2. Testing Tools & Dependencies

- **Backend:** Go `testing`, `net/http/httptest`, `github.com/stretchr/testify`, `github.com/shopspring/decimal`, `golang-migrate` (`migrate`).
- **Frontend:** `vitest`, `@vitest/coverage-v8`, `@testing-library/react`, `@testing-library/jest-dom`, `@testing-library/user-event`, `jsdom`, `msw`.

---

## 3. Database Testing Setup & `.env.test`

### Aturan Isolasi Database
- Integration test **wajib** menggunakan database khusus `business_management_test` (UTF-8 `utf8mb4` / `utf8mb4_unicode_ci`, engine `InnoDB`).
- Koneksi test hanya dibaca dari environment variable `TEST_DATABASE_URL` (atau file `.env.test`).
- Guard di `backend/tests/testutil/db.go`:
  - Menolak eksekusi jika `APP_ENV=production`.
  - Menolak eksekusi jika `TEST_DATABASE_URL` kosong (tidak pernah fallback ke `.env` utama).
  - Menolak eksekusi jika target database bukan `business_management_test`.
  - Memverifikasi `SELECT DATABASE()` pada koneksi aktif via `VerifyLiveTestDB()`.

### Langkah Penyiapan Awal
1. Salin template `.env.test.example` menjadi `.env.test` (jangan commit `.env.test`):
   ```env
   APP_ENV=test
   TEST_DATABASE_URL=kasir_test:<password>@tcp(127.0.0.1:3307)/business_management_test?charset=utf8mb4&parseTime=True&loc=UTC
   ```
2. Pastikan MySQL container aktif (`docker compose up -d mysql`) dan database `business_management_test` beserta user berhak akses minimal (`kasir_test` hanya untuk `business_management_test.*`) sudah dibuat.
3. Jalankan seluruh migration ke database testing:
   ```powershell
   migrate -path backend/migrations -database "mysql://kasir_test:<password>@tcp(127.0.0.1:3307)/business_management_test" up
   ```

---

## 4. Cara Menjalankan Test

### Backend Unit Tests
```powershell
cd backend
go vet ./...
go test -count=1 ./...
```

### Backend Integration Tests (`business_management_test`)
```powershell
cd backend
go test -tags=integration -count=1 -v ./tests/...
```

### Backend Coverage
```powershell
cd backend
go test -cover ./internal/... ./pkg/... ./tests/testutil/...
```

### Frontend Tests & Build
```powershell
cd frontend
npm run test            # Menjalankan seluruh Vitest suite
npm run test:watch      # Mode watch saat pengembangan
npm run test:coverage   # Menjalankan test + laporan coverage v8
npm run build           # Type-check (tsc -b) + Vite production build
```

> **Catatan Windows PowerShell:** Jika `npm` diblokir oleh ExecutionPolicy (`npm.ps1 cannot be loaded`), gunakan `npm.cmd run test`.

### Melalui Makefile
```powershell
make test-unit          # Unit test backend (-race)
make test-db-migrate    # Migrasi database testing
make test-integration   # Integration test backend
make test-coverage      # Generate coverage.out backend
make test-frontend      # Vitest frontend
make test               # Menjalankan test-unit + test-frontend
```

---

## 5. Database Safety Precautions
- Jangan pernah mengarahkan `TEST_DATABASE_URL` ke `business_management` (development) atau database production.
- Jangan menjalankan `cmd/seed` pada database production.
- Setiap integration test harus menggunakan identifier unik (`testutil.UniqueSuffix`) agar dapat dijalankan berulang kali secara independen tanpa mereset seluruh database.
- Operasi destruktif pada database test wajib melewati `testutil.GuardDestructiveOp()`.

---

## 6. Menambahkan Test Baru
- **Backend unit test:** Tambahkan `*_test.go` di package terkait; gunakan table-driven test dan subtest (`t.Run`), tanpa ketergantungan ke MySQL live.
- **Backend integration test:** Gunakan build tag `//go:build integration` di `backend/tests/`, buka DB melalui `testutil.OpenTestDB(t)`, buat fixture lewat `testutil.RegisterOwner` / `CreateProduct`, dan verifikasi baik HTTP response maupun record MySQL.
- **Frontend test:** Tambahkan `*.test.ts` / `*.test.tsx` di samping modul terkait; gunakan `renderWithProviders` (`src/test/test-utils.tsx`) dan mock endpoint dengan MSW (`src/test/server.ts`).

---

## 7. Troubleshooting Umum
- **`TEST_DATABASE_URL is required`:** Pastikan `.env.test` ada atau variabel `TEST_DATABASE_URL` sudah diset sebelum menjalankan integration test.
- **`compile: version "go1.26.0" does not match go tool version "go1.25.3"` saat `go test -cover ./...`:** Binary lokal `D:\Coding Setup\Golang\bin\go.exe` adalah Go `1.25.3` dengan `GOTOOLCHAIN=auto` yang mendelegasikan ke modul toolchain `1.26.0`. Package tanpa file test tetap memicu pemeriksaan versi compiler `1.25.3` saat `-cover` dijalankan. Solusi permanen: instal Go `1.26.0` secara native atau jalankan `go test -cover ./internal/... ./pkg/... ./tests/testutil/...`.
- **`go: -race requires cgo` / `gcc: executable file not found`:** Race detector Go membutuhkan `CGO_ENABLED=1` dan compiler C (`gcc`). Pada Windows, instal MSYS2/MinGW-w64 `gcc` atau jalankan `go test -race` di environment Linux/CI.
- **PowerShell `npm.ps1` UnauthorizedAccess:** Gunakan `npm.cmd` sebagai pengganti `npm`.
