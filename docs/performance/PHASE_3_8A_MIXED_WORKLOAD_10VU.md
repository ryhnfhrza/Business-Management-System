# Phase 3.8A — Mixed Workload Load Escalation (10 VUs)

Tanggal eksekusi: `2026-12-29T16:58:14Z` (23:58 WIB)  
Target: `http://127.0.0.1:18088` (`http://host.docker.internal:18088` dari container k6)  
Runner: `grafana/k6:0.55.0`

---

## 1. Pre-Flight Verification

- **Environment & Database Isolation:** `APP_ENV=test`, `TEST_DATABASE_URL` dari `.env.test` mengarah ke `business_management_test` (`49` tabel).
- **Pre-flight Health:** `GET /api/v1/health` -> `status=ok`, `env=test`, `database=connected`.
- **Konfigurasi Stage `10vu`:** Diverifikasi via `k6 inspect`: ramp-up `20s` (0 -> 10 VUs), steady-state `2m0s` (10 VUs), ramp-down `20s` (10 -> 0 VUs). Total fase VU `2m40s`.

---

## 2. Konfigurasi Benchmark

- **Scenario:** `tests/load/scenarios/mixed-workload.js` (read-only VU loop).
- **Virtual Users:** `10` VUs (`2m0s` steady-state).
- **Sampling Berkala:**
  - `db_pool`: setiap `2` detik (`59` sampel di `mixed-workload-10vu-20261229-235519-dbpool-samples.jsonl`).
  - Resource (Backend `api` + MySQL): setiap `4` detik (`29` sampel di `mixed-workload-10vu-20261229-235519-resource-samples.jsonl`).
- **Ringkasan JSON:** `tests/load/results/mixed-workload_10vu_2026-12-29T16-58-14-377Z.json`.

---

## 3. Distribusi Workload

| Modul | Target Bobot | VU Requests | Porsi Aktual | Endpoint |
|---|---:|---:|---:|---|
| `dashboard` | 20% | 840 | 19.65% | `GET /dashboard/summary?period=this_month&store_id=ALL \| {storeA}` |
| `products` | 20% | 878 | 20.54% | `GET /products?page=1&limit=20` / `GET /categories?page=1&limit=50` |
| `inventory` | 15% | 624 | 14.60% | `GET /inventory?store_id={storeA}&page=1&limit=20` |
| `finance` | 20% | 837 | 19.58% | `GET /incomes?store_id=ALL` / `GET /expenses?store_id={storeA}` |
| `reports` | 25% | 1096 | 25.64% | `GET /reports/sales?store_id=ALL` / `GET /reports/profit-loss?store_id={storeA}` |
| **Total VU Loop** | **100%** | **4275** | **100%** | **0 operasi write dalam VU loop** |

---

## 4. Fixture dan Isolasi Database

- Menggunakan tenant terisolasi baru (`load_mix_v2_*`) melalui `seedRealisticReportsFixtures()` pada fase `setup()` (`327` request: `1` health, `2` register/stores, `1` storeB, `1` payment-methods, `3` categories, `15` products/stock-in, `100` sales, `200` incomes/expenses, `4` store-manager setup).
- Data tenant lain tidak disentuh.

---

## 5. Metrics Per Modul (Murni VU Loop — Tanpa `setup()`)

| Modul | Requests | Error Rate | Avg | Med | p90 | p95 | p99 | Max |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| `dashboard` | 840 | 0% | 55.32 ms | 48.55 ms | 80.80 ms | 104.52 ms | 168.58 ms | 412.08 ms |
| `products` | 878 | 0% | 18.84 ms | 15.02 ms | 32.54 ms | 42.11 ms | 62.07 ms | 104.10 ms |
| `inventory` | 624 | 0% | 18.05 ms | 14.69 ms | 31.28 ms | 39.55 ms | 56.43 ms | 76.30 ms |
| `finance` | 837 | 0% | 21.86 ms | 17.21 ms | 37.98 ms | 48.30 ms | 75.34 ms | 124.45 ms |
| `reports` | 1096 | 0% | 30.14 ms | 24.55 ms | 49.13 ms | 64.96 ms | 101.71 ms | 281.35 ms |

*Total requests seluruh modul (`840 + 878 + 624 + 837 + 1096`) = `4275` (konsisten 100% dengan `vu_requests`).*

---

## 6. Metrics Agregat

- **Total VU requests:** `4275`
- **Setup requests (terpisah):** `327`
- **Total HTTP requests (`setup + VU`):** `4602`
- **Definisi RPS:**
  - **Total RPS (`http_reqs.rate` k6, mencakup `setup` + stage `2m40s`):** `26.81 req/s`
  - **VU RPS (`4275 / 160 s` durasi stage `2m40s`):** `26.72 req/s`
- **Definisi Error Rate:** `failed_requests / total_requests` = `0 / 4602 = 0%`
- **Latency Agregat (`http_req_duration`):** `avg 29.76 ms` | `med 22.63 ms` | `p90 55.29 ms` | `p95 68.55 ms` | `p99 115.96 ms` | `max 417.30 ms`
- **Reliability:** `HTTP 4xx = 0`, `HTTP 5xx = 0`, `HTTP 429 = 0`, `Timeout = 0`, `Checks = 4275 / 4275` (`0` failed)

---

## 7. DB Pool Sampling (`59` Sampel Berkala Setiap 2 Detik)

| Metrik Pool | Pre-Test | Peak Selama 10 VUs | Post-Test |
|---|---:|---:|---:|
| `max_open_connections` | `25` | `25` | `25` |
| `open_connections` | `1` | **`10`** | `10` |
| `in_use` | `0` | **`6`** | `0` |
| `idle` | `1` | — | `10` |
| `wait_count` | `0` | **`0`** | `0` |
| `wait_duration_ms` | `0` | **`0`** | `0` |

---

## 8. Backend dan MySQL Resources

- **Backend (`api` PID `17248`, Go lokal):**
  - Pre-test: CPU time `0.00 s`, Working Set `10.83 MiB`
  - Peak selama benchmark (`29` sampel): Working Set `171.03 MiB`
  - Post-test: CPU time `17.64 s`, Working Set `25.06 MiB` (`0` crash/restart)
- **MySQL (`kasir_mysql` container):**
  - Pre-test: CPU `0.90%`, Memory `500.3 MiB / 9.569 GiB`
  - Peak selama benchmark (`29` sampel): CPU **`23.78%`**
  - Post-test: CPU `2.74%`, Memory `504.9 MiB / 9.569 GiB`, PIDs `48`, **`RestartCount = 0`** (`0` OOM)

---

## 9. Perbandingan dengan 5 VUs (Phase 3.7)

| Metrik | 5 VUs (Phase 3.7) | 10 VUs (Phase 3.8A) | Perubahan |
|---|---:|---:|---|
| VU Requests (`durasi stage`) | `1525` (`2m0s`) | `4275` (`2m40s`) | `+180%` volume |
| RPS Total | `14.17 req/s` | `26.81 req/s` | **`+89.2%`** (hampir linear 2×) |
| Agregat Avg / p95 / p99 | `33.61 / 87.50 / 139.20 ms` | `29.76 / 68.55 / 115.96 ms` | **-11.5% avg / -21.7% p95** *(steady-state lebih lama & warm cache/pool)* |
| `dashboard` Avg / p95 / p99 | `61.89 / 127.35 / 224.06 ms` | `55.32 / 104.52 / 168.58 ms` | `-10.6% avg / -17.9% p95` |
| `products` Avg / p95 / p99 | `22.80 / 60.97 / 85.82 ms` | `18.84 / 42.11 / 62.07 ms` | `-17.4% avg / -30.9% p95` |
| `inventory` Avg / p95 / p99 | `21.84 / 51.56 / 68.04 ms` | `18.05 / 39.55 / 56.43 ms` | `-17.4% avg / -23.3% p95` |
| `finance` Avg / p95 / p99 | `24.53 / 53.23 / 114.40 ms` | `21.86 / 48.30 / 75.34 ms` | `-10.9% avg / -9.3% p95` |
| `reports` Avg / p95 / p99 | `35.70 / 85.58 / 125.50 ms` | `30.14 / 64.96 / 101.71 ms` | `-15.6% avg / -24.1% p95` |
| Error Rate | `0%` | `0%` | Stabil |
| Peak DB Pool (`open` / `in_use` / `wait`) | `5 / 3 / 0` | `10 / 6 / 0` | Pool naik 2×, `0` antrean |
| Backend CPU Time | `8.47 s` | `17.64 s` | `~2.08×` (proporsional dengan 2× VUs) |

---

## 10. Error dan Threshold

- **Stop conditions:** Tidak ada yang terpicu (`5xx = 0`, `error = 0%`, `p95 = 68.55 ms`, `wait_count = 0`, `RestartCount = 0`).
- **Threshold Agregat & Per-Modul (`p95 < 500 ms`, `p99 < 1000 ms`, `error < 1%`, `checks > 99%`, `5xx = 0`):** **SELURUHNYA PASS**.

---

## 11. Data Integrity Verification

| Tabel | Pre-Test | Post-Test | Delta | Penjelasan |
|---|---:|---:|---:|---|
| `sales` | 807 | 907 | `+100` | Tepat `100` transaksi dari `setup()` |
| `incomes` | 522 | 622 | `+100` | Tepat `100` pemasukan dari `setup()` |
| `expenses` | 568 | 668 | `+100` | Tepat `100` pengeluaran dari `setup()` |
| `stock_movements` | 1588 | 1698 | `+110` | `10` stock-in + `100` sales dari `setup()` |
| `account_mutations` | 890 | 890 | `0` | Tidak ada mutasi akun |

**0 operasi write** terjadi selama VU loop; data tenant lain tidak tersentuh.

---

## 12. Bottleneck yang Teridentifikasi

- Pada **10 VUs** (`26.81 RPS`), **belum terjadi bottleneck**:
  - `db_pool` hanya mencapai `peak_open = 10` dan `peak_in_use = 6` dari batas `25` (`wait_count = 0`).
  - `kasir_mysql` CPU mencapai puncak `23.78%` selama beban berlangsung (masih memiliki headroom besar pada mesin 10 core / 16 thread).
  - Modul `dashboard` tetap memiliki latensi tertinggi (`avg 55.32 ms`, `p95 104.52 ms`, `max 412.08 ms`).

---

## 13. Keputusan: Aman Melanjutkan ke 25 VUs?

**YA — AMAN untuk melanjutkan ke eskalasi 25 VUs (`Phase 3.8B`).**  
Alasan:
1. Throughput meningkat hampir linear (`14.17 -> 26.81 RPS`, `+89.2%`) tanpa degradasi latensi.
2. `db_pool` `wait_count = 0` dengan `peak_in_use = 6 / 25` (`24%` kapasitas pool).
3. Pada **25 VUs**, `open_connections` dan `in_use` diprediksi akan mulai mendekati batas `MaxOpenConns = 25`, sehingga uji 25 VUs adalah titik evaluasi yang tepat untuk mengamati apakah antrean pool mulai muncul.
