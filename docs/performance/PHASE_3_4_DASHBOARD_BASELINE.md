# Phase 3.4 — Dashboard Read-Only Load Testing Baseline (5 VUs)

Tanggal eksekusi: `2026-12-29T16:07:30Z` (23:07 WIB)  
Target: `http://127.0.0.1:18088` (`http://host.docker.internal:18088` dari container k6)  
Runner: `grafana/k6:0.55.0`

---

## 1. Pre-Flight Verification

- **Environment & Database Isolation:**
  - `APP_ENV=test` dan `TEST_DATABASE_URL` dari `.env.test`.
  - Verifikasi langsung ke `kasir_mysql`: `SELECT DATABASE(), COUNT(*) FROM information_schema.tables WHERE table_schema = DATABASE();` -> `business_management_test` (`49` tabel).
  - Pre-flight `GET /api/v1/health`: `status=ok`, `env=test`, `database=connected`, `service=business-management-saas-e2e`.
- **Authorization & Endpoint:**
  - `GET /api/v1/dashboard/summary` membutuhkan permission `dashboard.view` dan session cookie + `X-Business-ID` yang valid.
  - Tidak ada benchmark lain berjalan bersamaan; tidak ada operasi write di dalam VU loop.

---

## 2. Deskripsi Fixture dan Volume Data

Seluruh fixture dibuat **hanya pada fase `setup()`** untuk 1 tenant uji terisolasi (`load_dash_v2_*`) melalui `seedRealisticDashboardFixtures()` di `tests/load/helpers/data.js`:

| Entitas | Volume | Detail |
|---|---|---|
| Tenant & User | 1 tenant, 1 owner | `registerLoadTenant(..., 'load_dash_v2')` |
| Cabang (Stores) | 2 cabang | Store A (primary) + Store B (`Cabang B Load`) |
| Kategori | 1 produk, 2 pengeluaran | Produk + 2 kategori pengeluaran |
| Produk & Inventory | 5 produk | Stock-in `5000` pcs pada masing-masing cabang |
| Transaksi Penjualan (`sales`) | **100 transaksi** | 50 pada Store A + 50 pada Store B (`POST /pos/checkout` dengan `Idempotency-Key` unik) |
| Pemasukan (`incomes`) | **30 transaksi** | 10 Business-Level (`NULL`) + 10 Store A + 10 Store B (tersebar di tanggal bulan berjalan) |
| Pengeluaran (`expenses`) | **30 transaksi** | 10 Business-Level (`NULL`) + 10 Store A + 10 Store B (tersebar di 2 kategori & tanggal bulan berjalan) |

---

## 3. Konfigurasi Benchmark

- **Scenario:** `tests/load/scenarios/dashboard.js`
- **Stage:** `5vu` (ramp-up `20s` -> steady `1m20s` pada 5 VUs -> ramp-down `20s`, total durasi loop `2m0s`)
- **Permintaan per iterasi (Read-Only):**
  1. `dashboard_all`: `GET /api/v1/dashboard/summary?period=this_month&store_id=ALL`
  2. `dashboard_store`: `GET /api/v1/dashboard/summary?period=this_month&store_id=<storeA>`
- **Summary JSON:** `tests/load/results/dashboard_5vu_2026-12-29T16-07-30-981Z.json`
- **Docker & DBPool Snapshot:** `tests/load/results/dashboard-5vu-20261229-230521-docker-stats.txt`

---

## 4. Hasil Seluruh Metrics

### A. HTTP Performance (Keseluruhan — termasuk `setup()`)
- **Total requests:** `1833` (`825` iterasi × 2 GET + `183` request `setup()`)
- **Requests per second (RPS):** `14.4 req/s`
- **Average latency:** `57.56 ms`
- **Median (`med`):** `52.24 ms`
- **p90:** `75.94 ms`
- **p95:** `89.05 ms`
- **p99:** `202.88 ms`
- **Max:** `797.52 ms`

### B. Per-Endpoint Performance (Murni VU Loop Read-Only)

| Endpoint | Requests | Error Rate | Avg | Med | p90 | p95 | p99 | Max |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| `dashboard_all` (`store_id=ALL`) | 825 | 0% | 65.43 ms | 60.11 ms | 79.30 ms | 95.77 ms | 211.12 ms | 797.52 ms |
| `dashboard_store` (`store_id=Store A`) | 825 | 0% | 53.73 ms | 45.94 ms | 72.69 ms | 82.85 ms | 202.79 ms | 335.94 ms |

### C. Reliability
- **HTTP error rate:** `0%`
- **HTTP 4xx / 5xx / 429 / Timeout:** `0` / `0` / `0` / `0`
- **Checks:** `3300` passed / `0` failed (`100%`)
- **Unexpected errors:** `0`

### D. System Resources
- **Backend (`api` PID `87248`, Go lokal):**
  - Pre-test: CPU time `0.00 s`, Working Set `50.31 MiB`
  - Post-test (termasuk `setup()` 100 checkout + 60 finance): CPU time `11.23 s`, Working Set `60.88 MiB`
- **MySQL (`kasir_mysql` container):**
  - Pre-test: CPU `0.72%`, Memory `499.2 MiB / 9.569 GiB`, Net I/O `102 MB / 185 MB`, PIDs `46`
  - Post-test: CPU `0.86%`, Memory `500.1 MiB / 9.569 GiB`, Net I/O `138 MB / 288 MB`, PIDs `46`
  - **Container restart / OOM:** `0` (`RestartCount = 0`)

---

## 5. Perbandingan dengan Baseline Dashboard Sebelumnya (Phase 3.3)

| Metrik | Phase 3.3 (Data Minimal: 0 Sales, 0 Finance) | Phase 3.4 (Data Realistis: 100 Sales, 30 Inc, 30 Exp) |
|---|---|---|
| Requests (VU loop) | `911` (`dashboard_summary` 1×/iter) | `1650` (`825` `ALL` + `825` `Store`) |
| `dashboard_all` Avg / p95 / p99 | `60.67 ms` / `101.36 ms` / `168.72 ms` *(1 store)* | `65.43 ms` / `95.77 ms` / `211.12 ms` |
| `dashboard_store` Avg / p95 / p99 | — | `53.73 ms` / `82.85 ms` / `202.79 ms` |
| Max Latency | `386.08 ms` | `797.52 ms` (`dashboard_all`), `335.94 ms` (`dashboard_store`) |
| Error / 429 / 5xx | `0` | `0` |
| MySQL CPU (Post-test) | `2.63%` | `0.86%` |

---

## 6. Analisis Perubahan Performa

1. **`dashboard_all` vs `dashboard_store`:** `dashboard_all` rata-rata `~11.7 ms` lebih lambat (`65.43 ms` vs `53.73 ms`) karena mengagregasi 100 transaksi penjualan, 30 pemasukan, dan 30 pengeluaran di 2 cabang + level bisnis, sedangkan `dashboard_store` hanya memproses data Store A (50 sales, 10 pemasukan, 10 pengeluaran).
2. **Kenaikan `p99` & `Max` pada data realistis:** `p99` naik dari `168.72 ms` ke `202–211 ms` dan `max` mencapai `797.52 ms` pada `dashboard_all` karena volume baris yang diagregasi serta query `ListIncomes`/`ListExpenses` pada rentang bulan berjalan kini benar-benar memproses baris data nyata.
3. **Stabilitas di 5 VUs:** Meskipun terdapat 19 query sequential per request dashboard, `p95` (`95.77 ms` & `82.85 ms`) masih jauh di bawah batas SLO `500 ms`.

---

## 7. Database Pool Metrics (`sql.DB.Stats()` — Test-Only Health Endpoint)

Observabilitas `db_pool` ditambahkan secara aman khusus `APP_ENV == "test"` pada `GET /api/v1/health` (disembunyikan pada `production` dan `development`):

| Metrik | Pre-Test | Post-Test |
|---|---:|---:|
| `max_open_connections` | `25` | `25` |
| `open_connections` | `1` | `5` |
| `in_use` | `0` | `0` |
| `idle` | `1` | `5` |
| `wait_count` | `0` | `0` |
| `wait_duration_ms` | `0` | `0` |

**Kesimpulan Pool:** Pada 5 VUs, hanya `5` koneksi yang dibuka dari batas `25` dan `wait_count = 0` (`0 ms` antrean).

---

## 8. Bottleneck yang Teridentifikasi

- Belum ada saturasi CPU, memory, rate limiter, maupun antrean connection pool pada 5 VUs.
- Pola **19 query sequential** di `GetDashboardSummary` tetap menjadi faktor utama yang menentukan latensi dasar (`~54–65 ms` pada 5 VUs), dan `max` `797.52 ms` pada `dashboard_all` menunjukkan sensitivitas terhadap jumlah baris yang di-scan.

---

## 9. Threshold PASS / FAIL

| Threshold | Target | Hasil Aktual | Status |
|---|---|---|---|
| `http_req_duration p(95)` | `< 500 ms` | `89.05 ms` (`ALL: 95.77 ms`, `Store: 82.85 ms`) | **PASS** |
| `http_req_duration p(99)` | `< 1000 ms` | `202.88 ms` (`ALL: 211.12 ms`, `Store: 202.79 ms`) | **PASS** |
| `http_req_failed` | `< 1%` | `0%` | **PASS** |
| `checks` | `> 99%` | `100%` (`3300 / 3300`) | **PASS** |
| Unexpected HTTP 5xx | `0` | `0` | **PASS** |

**Status Keseluruhan: PASS**

---

## 10. Rekomendasi Tahap Selanjutnya

1. **Aman melanjutkan ke Finance Read-Only Baseline (5 VUs)** atau skenario read-only lainnya (`reports.js`) setelah mendapat persetujuan.
2. **Jangan dulu melakukan optimasi query dashboard** sebelum seluruh baseline skenario read-only selesai diukur agar perbandingan antar-fase tetap objektif.
