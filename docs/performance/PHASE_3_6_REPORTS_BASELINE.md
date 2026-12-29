# Phase 3.6 — Reports Read-Only Load Testing Baseline (5 VUs)

Tanggal eksekusi: `2026-12-29T16:19:36Z` (23:19 WIB)  
Target: `http://127.0.0.1:18088` (`http://host.docker.internal:18088` dari container k6)  
Runner: `grafana/k6:0.55.0`

---

## 1. Pre-Flight Verification

- **Environment & Database Isolation:**
  - `APP_ENV=test` dan `TEST_DATABASE_URL` dari `.env.test`.
  - Verifikasi langsung ke `kasir_mysql`: `business_management_test` (`49` tabel).
  - Pre-flight `GET /api/v1/health`: `status=ok`, `env=test`, `database=connected`, `service=business-management-saas-e2e`.
- **Keamanan & Isolasi Output:**
  - Tidak ada operasi write dalam VU loop; tidak ada credential atau session token pada file hasil JSON/JSONL.

---

## 2. Daftar Endpoint yang Diuji (Berdasarkan Implementasi Aktual `router.go`)

Seluruh endpoint membutuhkan permission `report.view`, session cookie, dan `X-Business-ID`:

| Skenario | Method & Path | Query Parameters | Cakupan |
|---|---|---|---|
| `reports_sales` | `GET /api/v1/reports/sales` | `period=this_month&store_id=ALL \| {storeA}` | Business-Level & Store-Level |
| `reports_income` | `GET /api/v1/reports/income` | `period=this_month&store_id=ALL \| {storeA}` | Business-Level & Store-Level |
| `reports_expense` | `GET /api/v1/reports/expenses` | `period=this_month&store_id=ALL \| {storeA}` | Business-Level & Store-Level |
| `reports_profit_loss` | `GET /api/v1/reports/profit-loss` | `period=this_month&store_id=ALL \| {storeA}` | Business-Level & Store-Level |
| `reports_inventory` | `GET /api/v1/reports/inventory/analytics` | `store_id=ALL \| {storeA}` | Business-Level & Store-Level |
| `reports_store_manager` | `GET /api/v1/reports/sales` (`STORE_MANAGER`) | `period=this_month` (tanpa `store_id`) | Store A (`completed_count == 50`) |

---

## 3. Deskripsi Fixture

Dibuat pada fase `setup()` untuk tenant terisolasi `load_rep_v2_*` melalui `seedRealisticReportsFixtures()` di `tests/load/helpers/data.js`:
- **2 cabang:** Store A (primary) & Store B (`Cabang B Rep`).
- **5 produk & inventory:** stock-in `5000` pcs pada masing-masing cabang.
- **100 transaksi penjualan (`sales`):** 50 Store A + 50 Store B.
- **100 pemasukan (`incomes`) & 100 pengeluaran (`expenses`):** masing-masing 34 Business-Level (`store_id=NULL`), 33 Store A, 33 Store B, tersebar pada tanggal bulan berjalan.
- **1 `STORE_MANAGER` Cabang A:** dengan permission `report.view`.

---

## 4. Konfigurasi VU dan Durasi

- **Stage:** `5vu` (ramp-up `20s` -> steady `1m20s` pada 5 VUs -> ramp-down `20s`, durasi loop `2m0s`, `534` iterasi selesai).

---

## 5 & 6. Metrics Setiap Endpoint & Skenario (HTTP Performance)

Berdasarkan `tests/load/results/reports_5vu_2026-12-29T16-19-36-593Z.json`:

| Kategori / Endpoint | Requests | RPS | Avg | p50 (Med) | p90 | p95 | p99 | Max |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| **Keseluruhan (termasuk `setup()` 327 req)** | 6201 | 44.90 | 42.05 ms | 29.52 ms | 71.17 ms | 109.00 ms | 286.33 ms | 509.04 ms |
| `reports_sales` | 1068 | — | 64.98 ms | 44.39 ms | 112.79 ms | 204.34 ms | 423.64 ms | 509.04 ms |
| `reports_income` | 1068 | — | 37.83 ms | 25.17 ms | 69.58 ms | 103.91 ms | 269.99 ms | 375.85 ms |
| `reports_expense` | 1068 | — | 35.60 ms | 26.06 ms | 59.71 ms | 88.29 ms | 223.51 ms | 334.88 ms |
| `reports_profit_loss` | 1068 | — | 44.20 ms | 33.60 ms | 77.43 ms | 107.99 ms | 254.40 ms | 346.18 ms |
| `reports_inventory` | 1068 | — | 22.10 ms | 16.81 ms | 37.27 ms | 47.17 ms | 107.95 ms | 262.82 ms |
| `reports_store_manager` | 534 | — | 46.24 ms | 34.33 ms | 68.76 ms | 93.92 ms | 350.32 ms | 438.39 ms |

---

## 7. Error Rate, 4xx, 5xx, 429, Timeout

- **HTTP error rate:** `0%` (keseluruhan dan seluruh 6 kategori)
- **HTTP 4xx / 5xx / 429 / Timeout:** `0` / `0` / `0` / `0`
- **Checks:** `6408` passed / `0` failed (`100%`)
  - *Rincian selisih `6201` total requests vs `5874` VU requests:* `5874` (`1068×5 + 534`) berasal dari VU loop, sedangkan tepat `327` request berasal dari `setup()` (`1` health + `2` register/stores + `1` storeB + `1` payment-methods + `3` categories + `15` products/stock-in + `100` sales + `200` incomes/expenses + `4` store-manager setup).
  - *Rincian `6408` checks:* `534` iterasi × (`10` check dari 5 kategori laporan + `2` check pada `reports_store_manager`) = `6408` checks. Sampling DBPool (`69` request) dilakukan di luar container k6 sehingga tidak masuk hitungan `6201`.

---

## 8. Backend dan MySQL Resource Usage

- **Backend (`api` PID `68924`, Go lokal):**
  - Pre-test: CPU time `0.03 s`, Working Set `10.85 MiB`
  - Post-test (termasuk `setup()` 300 write + 534 iterasi × 11 GET): CPU time `32.61 s`, Working Set `23.81 MiB`
- **MySQL (`kasir_mysql` container):**
  - Pre-test: CPU `0.67%`, Memory `502.8 MiB / 9.569 GiB`, Net I/O `180 MB / 434 MB`, PIDs `46`
  - Post-test: CPU `0.78%`, Memory `503.7 MiB / 9.569 GiB`, Net I/O `217 MB / 528 MB`, PIDs `46`
  - **Container restart / OOM:** `0` (`RestartCount = 0`)

---

## 9. DB Pool Sampling (`69` Sampel Berkala Setiap 2 Detik)

Sumber: `tests/load/results/reports-5vu-20261229-231715-dbpool-samples.jsonl`:

| Metrik Pool | Pre-Test | Peak Selama Benchmark (`69` sampel) | Post-Test |
|---|---:|---:|---:|
| `max_open_connections` | `25` | `25` | `25` |
| `open_connections` | `1` | **`6`** | `6` |
| `in_use` | `0` | **`5`** | `0` |
| `idle` | `1` | — | `6` |
| `wait_count` | `0` | **`0`** | `0` |
| `wait_duration_ms` | `0` | **`0`** | `0` |

---

## 10. Threshold PASS / FAIL

| Threshold | Target | Hasil Aktual | Status |
|---|---|---|---|
| `http_req_duration p(95)` | `< 500 ms` | `109.00 ms` (maks per endpoint: `204.34 ms`) | **PASS** |
| `http_req_duration p(99)` | `< 1000 ms` | `286.33 ms` (maks per endpoint: `423.64 ms`) | **PASS** |
| `http_req_failed` | `< 1%` | `0%` | **PASS** |
| `checks` | `> 99%` | `100%` (`6408 / 6408`) | **PASS** |
| Unexpected HTTP 5xx | `0` | `0` | **PASS** |

**Status Keseluruhan: PASS**

---

## 11. Perbandingan dengan Phase 3.4 dan Phase 3.5 (Semua pada 5 VUs)

| Metrik | Phase 3.4 (Dashboard) | Phase 3.5 (Finance) | Phase 3.6 (Reports) |
|---|---:|---:|---:|
| Throughput (RPS) | `14.40 req/s` | `71.35 req/s` | `44.90 req/s` |
| Avg / p95 / p99 | `57.56 / 89.05 / 202.88 ms` | `17.09 / 34.36 / 65.96 ms` | `42.05 / 109.00 / 286.33 ms` |
| Peak `open_connections` / `in_use` | `5` *(post-test)* | `6 / 5` *(68 sampel)* | `6 / 5` *(69 sampel)* |
| `wait_count` | `0` | `0` | `0` |

---

## 12. Potensi Bottleneck & Analisis `EXPLAIN`

1. **`reports_sales` adalah endpoint laporan paling berat (`avg 64.98 ms`, `p95 204.34 ms`, `p99 423.64 ms`, `max 509.04 ms`):**
   - Menjalankan beberapa query sequential (`GetSalesAggregation`, `GetTotalItemsSold`, `GetSalesByPaymentMethod`, `GetTopSellingProducts`, `GetSalesForTrend`) + query detail/list.
2. **Hasil `EXPLAIN` pada `business_management_test` (read-only):**
   - `sales`: MySQL memilih key `uq_sales_business_trx_number` (`type=ref` pada `business_id`, `Using where`) meski `idx_sales_business_created` tersedia di `possible_keys` saat data per tenant masih kecil; pada skala data besar, filter rentang tanggal + `store_id` pada `sales` perlu dipantau agar tidak melakukan range scan lebar.
   - `expenses` (`GetExpenseBreakdownByCategory`): `GROUP BY ec.id, ec.name` memicu `Using where; Using temporary`.
   - `incomes`: `type=ref` pada `business_id` (`Using where`).
3. **CPU Backend:** Total CPU time Go naik ke `32.61 s` (tertinggi dibanding Phase 3.4 & 3.5) karena agregasi + serialisasi JSON beberapa tabel laporan secara berurutan.

---

## 13. Rekomendasi Tahap Selanjutnya

1. **Aman melanjutkan ke skenario Mixed Workload (`mixed-workload.js`, `5vu`)** atau mulai eskalasi bertahap (`10vu` -> `25vu`) untuk melihat titik di mana `wait_count` mulai naik dari `0` dan latensi `reports_sales` mendekati threshold `500 ms`.
2. Belum diperlukan optimasi kode produksi pada tahap baseline 5 VUs karena seluruh threshold tercapai dengan margin yang aman.
