# Phase 3.7 — Mixed Workload Load Testing Baseline (5 VUs)

Tanggal eksekusi: `2026-12-29T16:24:56Z` (23:24 WIB)  
Target: `http://127.0.0.1:18088` (`http://host.docker.internal:18088` dari container k6)  
Runner: `grafana/k6:0.55.0`

---

## 1. Pre-Flight Verification

- **Environment & Database Isolation:** `APP_ENV=test`, `TEST_DATABASE_URL` dari `.env.test` menunjuk ke `business_management_test` (`49` tabel).
- **Pre-flight Health:** `GET /api/v1/health` -> `status=ok`, `env=test`, `database=connected`.
- **Sampling DBPool & Resources:** Sampler `Start-Job` setiap `2` detik aktif selama benchmark, plus pencatatan CPU/memory backend Go dan container `kasir_mysql`.

---

## 2. Penjelasan Selisih Metrics Phase 3.6

Pada Phase 3.6 (`reports.js`):
- **Selisih `6201` total requests vs `5874` VU requests (`327` requests):**
  - `5874` requests (`1068 × 5` kategori + `534 × 1` store manager) berasal dari VU loop.
  - `327` requests berasal dari fase `setup()` (`1` health + `2` register/stores + `1` storeB + `1` payment-methods + `3` categories + `15` products/stock-in + `100` sales + `200` incomes/expenses + `4` store-manager setup). `5874 + 327 = 6201` (cocok 100%).
- **Sumber `6408` checks:**
  - `534` iterasi × (`10` checks dari 5 kategori laporan + `2` checks pada `reports_store_manager`) = `6408` checks.
- **Health monitoring (`69` sampel DBPool):** Berjalan di PowerShell di luar container k6 sehingga tidak termasuk hitungan `6201` `http_reqs`. Laporan [PHASE_3_6_REPORTS_BASELINE.md](PHASE_3_6_REPORTS_BASELINE.md) telah diperbarui dengan rincian ini.

---

## 3. Distribusi Workload (Read-Only `mixed-workload.js`)

| Modul | Target Bobot | Aktual Requests | Aktual Porsi VU Loop | Endpoint Aktual |
|---|---:|---:|---:|---|
| Dashboard | 20% | 304 | 19.93% | `GET /dashboard/summary?period=this_month&store_id=ALL \| {storeA}` |
| Products | 20% | 318 | 20.85% | `GET /products?page=1&limit=20` / `GET /categories?page=1&limit=50` |
| Inventory | 15% | 233 | 15.28% | `GET /inventory?store_id={storeA}&page=1&limit=20` |
| Finance | 20% | 304 | 19.93% | `GET /incomes?store_id=ALL` / `GET /expenses?store_id={storeA}` |
| Reports | 25% | 366 | 24.00% | `GET /reports/sales?store_id=ALL` / `GET /reports/profit-loss?store_id={storeA}` |
| **Total VU Loop** | **100%** | **1525** | **100%** | **0 operasi write dalam VU loop** |

*(Tambahan `327` request berasal dari `setup()` sehingga `total_requests = 1852`.)*

---

## 4. Deskripsi Fixture

Menggunakan `seedRealisticReportsFixtures()` untuk tenant terisolasi `load_mix_v2_*`:
- `2` cabang (Store A + Store B), `5` produk + inventory pada kedua cabang, `100` sales, `100` incomes (Business-Level, Store A, Store B), dan `100` expenses (Business-Level, Store A, Store B).

---

## 5. Konfigurasi VU dan Durasi

- **Stage:** `5vu` (ramp-up `20s` -> steady `1m20s` pada 5 VUs -> ramp-down `20s`, durasi loop `2m0s`, `1525` iterasi selesai).

---

## 6. Metrics Per Modul

Berdasarkan `tests/load/results/mixed-workload_5vu_2026-12-29T16-24-56-593Z.json`:

| Modul | Requests | Error Rate | Avg | Med | p90 | p95 | p99 | Max |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| `dashboard` | 304 | 0% | 61.89 ms | 48.05 ms | 107.02 ms | 127.35 ms | 224.06 ms | 354.11 ms |
| `products` | 318 | 0% | 22.80 ms | 15.17 ms | 46.72 ms | 60.97 ms | 85.82 ms | 130.75 ms |
| `inventory` | 233 | 0% | 21.84 ms | 15.79 ms | 39.31 ms | 51.56 ms | 68.04 ms | 121.57 ms |
| `finance` | 304 | 0% | 24.53 ms | 17.65 ms | 45.70 ms | 53.23 ms | 114.40 ms | 141.21 ms |
| `reports` | 366 | 0% | 35.70 ms | 26.01 ms | 67.45 ms | 85.58 ms | 125.50 ms | 257.80 ms |

---

## 7. Metrics Agregat (Keseluruhan — termasuk `setup()` 327 req)

- **Total requests:** `1852` (`14.17 req/s`)
- **Latency:** `avg 33.61 ms` | `med 24.96 ms` | `p90 62.82 ms` | `p95 87.50 ms` | `p99 139.20 ms` | `max 366.83 ms`
- **Reliability:** `error_rate = 0%`, `http_4xx = 0`, `http_5xx = 0`, `http_429 = 0`, `timeout = 0`
- **Checks:** `1525` passed / `0` failed (`100%`)

---

## 8. Database Pool Sampling (`66` Sampel Setiap 2 Detik)

Sumber: `tests/load/results/mixed-workload-5vu-20261229-232243-dbpool-samples.jsonl`:

| Metrik Pool | Pre-Test | Peak Selama Benchmark (`66` sampel) | Post-Test |
|---|---:|---:|---:|
| `max_open_connections` | `25` | `25` | `25` |
| `open_connections` | `1` | **`5`** | `5` |
| `in_use` | `0` | **`3`** | `0` |
| `idle` | `1` | — | `5` |
| `wait_count` | `0` | **`0`** | `0` |
| `wait_duration_ms` | `0` | **`0`** | `0` |

---

## 9. Backend dan MySQL Resource Usage

- **Backend (`api` PID `121220`, Go lokal):**
  - Pre-test: CPU time `0.02 s`, Working Set `10.99 MiB`
  - Post-test (termasuk `setup()` 327 req + 1525 iterasi): CPU time `8.47 s`, Working Set `23.57 MiB`
- **MySQL (`kasir_mysql` container):**
  - Pre-test: CPU `2.56%`, Memory `503.7 MiB / 9.569 GiB`, Net I/O `217 MB / 528 MB`, PIDs `46`
  - Post-test: CPU `0.75%`, Memory `506.2 MiB / 9.569 GiB`, Net I/O `234 MB / 581 MB`, PIDs `46`
  - **Container restart / OOM:** `0` (`RestartCount = 0`)

---

## 10. Perbandingan dengan Baseline Sebelumnya (Semua pada 5 VUs)

| Modul | Isolated Baseline (p95 / p99) | Mixed Workload (p95 / p99) | Perubahan |
|---|---|---|---|
| `dashboard` | `95.77 ms / 211.12 ms` *(Phase 3.4)* | `127.35 ms / 224.06 ms` | `+31.58 ms` pada p95 (masih jauh < 500 ms) |
| `products` | `34.74 ms / 73.30 ms` *(Phase 3.2)* | `60.97 ms / 85.82 ms` | `+26.23 ms` pada p95 (data + multi-modul aktif) |
| `finance` | `34.36 ms / 65.96 ms` *(Phase 3.5)* | `53.23 ms / 114.40 ms` | `+18.87 ms` pada p95 |
| `reports` | `109.00 ms / 286.33 ms` *(Phase 3.6)* | `85.58 ms / 125.50 ms` | Lebih cepat karena `sleep(0.3)` + campuran `profit-loss` & `sales` |

---

## 11. Threshold PASS / FAIL (Agregat & Per Modul)

- **Agregat:** `p95 = 87.50 ms < 500 ms`, `p99 = 139.20 ms < 1000 ms`, `error = 0% < 1%`, `checks = 100% > 99%`, `5xx = 0` -> **PASS**
- **Per Modul (`dashboard`, `products`, `inventory`, `finance`, `reports`):** Seluruh modul memiliki `p95 <= 127.35 ms < 500 ms`, `p99 <= 224.06 ms < 1000 ms`, dan `error = 0%` -> **PASS**

**Status Keseluruhan: PASS**

---

## 12. Bottleneck yang Ditemukan

- Tidak ada saturasi DB pool (`peak_open = 5`, `peak_in_use = 3`, `wait_count = 0`), CPU, maupun memory pada 5 VUs.
- Modul `dashboard` tetap menjadi kontributor latensi tertinggi (`avg 61.89 ms`, `p95 127.35 ms`, `max 354.11 ms`) karena 19 query sequential per request, diikuti `reports` (`avg 35.70 ms`, `p95 85.58 ms`).

---

## 13. Data Integrity Verification

Perbandingan jumlah baris aktual di `business_management_test` sebelum vs sesudah benchmark:

| Tabel | Pre-Test | Post-Test | Delta | Penjelasan |
|---|---:|---:|---:|---|
| `sales` | 707 | 807 | `+100` | Tepat `100` transaksi dari `setup()` |
| `incomes` | 422 | 522 | `+100` | Tepat `100` pemasukan dari `setup()` |
| `expenses` | 468 | 568 | `+100` | Tepat `100` pengeluaran dari `setup()` |
| `stock_movements` | 1478 | 1588 | `+110` | `10` stock-in + `100` sales dari `setup()` |
| `account_mutations` | 890 | 890 | `0` | Tidak ada mutasi akun |

**Kesimpulan Integritas:** **0 operasi write** terjadi selama VU loop; data tenant lain tidak tersentuh.

---

## 14. Rekomendasi Load Escalation

1. Seluruh baseline **5 VUs** (`health-check`, `products`, `dashboard`, `finance`, `reports`, `mixed-workload`) telah **PASS** dengan margin SLO yang besar (`p95 <= 127 ms` vs `500 ms`) dan `wait_count = 0`.
2. **Siap melanjutkan ke Load Escalation bertahap** (`10vu` -> `25vu` -> `50vu`) dimulai dari `mixed-workload.js` atau `dashboard.js` untuk mengamati kapan `db_pool.wait_count` mulai meningkat mendekati `MaxOpenConns=25`.
