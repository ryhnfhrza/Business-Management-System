# Phase 3.5 — Finance Read-Only Load Testing Baseline (5 VUs)

Tanggal eksekusi: `2026-12-29T16:13:56Z` (23:13 WIB)  
Target: `http://127.0.0.1:18088` (`http://host.docker.internal:18088` dari container k6)  
Runner: `grafana/k6:0.55.0`

---

## 1. Pre-Flight Verification

- **Environment & Database Isolation:**
  - `APP_ENV=test` dan `TEST_DATABASE_URL` dari `.env.test`.
  - Verifikasi langsung ke `kasir_mysql`: `SELECT DATABASE(), COUNT(*) FROM information_schema.tables WHERE table_schema = DATABASE();` -> `business_management_test` (`49` tabel).
  - Pre-flight `GET /api/v1/health`: `status=ok`, `env=test`, `database=connected`, `service=business-management-saas-e2e`.
- **Keamanan & Isolasi Output:**
  - Tidak ada credential maupun session token di dalam file ringkasan JSON (`finance_5vu_*.json`) maupun log DBPool (`*-dbpool-samples.jsonl`).

---

## 2. Deskripsi Fixture

Seluruh fixture dibuat **hanya pada fase `setup()`** untuk 1 tenant uji terisolasi (`load_fin_*`) melalui `seedRealisticFinanceFixtures()` di `tests/load/helpers/data.js`:

| Entitas | Volume | Detail |
|---|---|---|
| Tenant & Akun | 1 tenant, 1 `OWNER`, 1 `STORE_MANAGER` | `STORE_MANAGER` ditempatkan di Store A dengan permission `finance.view` via override |
| Cabang (Stores) | 2 cabang | Store A (primary) + Store B (`Cabang B Fin`) |
| Cash Accounts | **3 akun kas** | `Kas Pusat Load` (`store_id=NULL`), `Kas Cabang A Load`, `Kas Cabang B Load` |
| Kategori Pengeluaran | 2 kategori | `Operasional Fin` & `Utilitas Fin` |
| Pemasukan (`incomes`) | **100 transaksi** | 34 Business-Level (`Kas Pusat`), 33 Store A (`Kas Cabang A`), 33 Store B (`Kas Cabang B`) |
| Pengeluaran (`expenses`) | **100 transaksi** | 34 Business-Level (`Kas Pusat`), 33 Store A (`Kas Cabang A`), 33 Store B (`Kas Cabang B`) |
| `account_mutations` | **200 mutasi** | Terbentuk otomatis dari 100 pemasukan + 100 pengeluaran |

---

## 3. Endpoint dan Skenario yang Diuji (`tests/load/scenarios/finance.js`)

Seluruh request pada VU loop adalah **GET / read-only** (tanpa operasi write maupun perubahan saldo):

1. **`finance_business_level` (OWNER):**
   - `GET /api/v1/incomes?store_id=ALL&page=1&limit=20`
   - `GET /api/v1/expenses?store_id=ALL&page=1&limit=20`
   - `GET /api/v1/incomes/{bizIncId}`
   - `GET /api/v1/expenses/{bizExpId}`
   - `GET /api/v1/cash-accounts`
2. **`finance_store_level` (OWNER):**
   - `GET /api/v1/incomes?store_id={storeA}&page=1&limit=20`
   - `GET /api/v1/expenses?store_id={storeA}&page=1&limit=20`
   - `GET /api/v1/incomes/{storeAIncId}`
   - `GET /api/v1/expenses/{storeAExpId}`
3. **`finance_store_manager` (`STORE_MANAGER` Cabang A):**
   - `GET /api/v1/incomes?page=1&limit=20` (verifikasi seluruh item ber-`store_id == storeA`)
   - `GET /api/v1/expenses?page=1&limit=20` (verifikasi seluruh item ber-`store_id == storeA`)
   - `GET /api/v1/incomes/{storeAIncId}`
   - `GET /api/v1/expenses/{storeAExpId}`

---

## 4. Jumlah VU dan Durasi

- **Stage:** `5vu` (ramp-up `20s` -> steady `1m20s` pada 5 VUs -> ramp-down `20s`, total durasi loop `2m0s`, `720` iterasi selesai).

---

## 5 & 6. Metrics Setiap Endpoint & Skenario (HTTP Performance)

Berdasarkan `tests/load/results/finance_5vu_2026-12-29T16-13-56-888Z.json`:

| Kategori / Skenario | Requests | RPS | Avg | p50 (Med) | p90 | p95 | p99 | Max |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| **Keseluruhan (termasuk `setup()`)** | 9573 | 71.35 | 17.09 ms | 13.73 ms | 26.25 ms | 34.36 ms | 65.96 ms | 443.07 ms |
| `finance_business_level` | 3600 | — | 17.13 ms | 14.58 ms | 27.55 ms | 33.09 ms | 57.44 ms | 116.26 ms |
| `finance_store_level` | 2880 | — | 14.94 ms | 12.94 ms | 23.42 ms | 27.73 ms | 44.32 ms | 89.37 ms |
| `finance_store_manager` | 2880 | — | 15.59 ms | 13.50 ms | 21.42 ms | 26.59 ms | 55.79 ms | 88.31 ms |

---

## 7. Reliability (HTTP Error, 4xx, 5xx, 429, Timeout)

- **HTTP error rate:** `0%` (pada keseluruhan dan ketiga skenario)
- **HTTP 4xx / 5xx / 429 / Timeout:** `0` / `0` / `0` / `0`
- **Checks:** `10800` passed / `0` failed (`100%`)

---

## 8. Backend dan MySQL Resource Usage

- **Backend (`api` PID `117224`, Go lokal):**
  - Pre-test: CPU time `0.00 s`, Working Set `49.89 MiB`
  - Post-test (termasuk `setup()` 200 write finance + 720 iterasi × 13 GET): CPU time `17.94 s`, Working Set `61.71 MiB`
- **MySQL (`kasir_mysql` container):**
  - Pre-test: CPU `0.76%`, Memory `502.5 MiB / 9.569 GiB`, Net I/O `138 MB / 288 MB`, PIDs `46`
  - Post-test: CPU `0.73%`, Memory `502.6 MiB / 9.569 GiB`, Net I/O `180 MB / 434 MB`, PIDs `46`
  - **Container restart / OOM:** `0` (`RestartCount = 0`)

---

## 9. DB Pool Metrics Selama Benchmark (Sampling Berkala 2 Detik)

Diambil secara berkala setiap `2` detik selama eksekusi (`68` sampel di `tests/load/results/finance-5vu-20261229-231140-dbpool-samples.jsonl`):

| Metrik Pool | Pre-Test | Peak Selama Benchmark (`68` sampel) | Post-Test |
|---|---:|---:|---:|
| `max_open_connections` | `25` | `25` | `25` |
| `open_connections` | `1` | **`6`** | `6` |
| `in_use` | `0` | **`5`** | `0` |
| `idle` | `1` | — | `6` |
| `wait_count` | `0` | **`0`** | `0` |
| `wait_duration_ms` | `0` | **`0`** | `0` |

**Kesimpulan Pool:** Pada beban `71.35 RPS` (5 VUs), pool MySQL hanya memakai maksimal `5` koneksi aktif (`6` terbuka dari batas `25`) dengan **`0` antrean (`wait_count = 0`)**.

---

## 10. Threshold PASS / FAIL

| Threshold | Target | Hasil Aktual | Status |
|---|---|---|---|
| `http_req_duration p(95)` | `< 500 ms` | `34.36 ms` (maks per skenario: `33.09 ms`) | **PASS** |
| `http_req_duration p(99)` | `< 1000 ms` | `65.96 ms` (maks per skenario: `57.44 ms`) | **PASS** |
| `http_req_failed` | `< 1%` | `0%` | **PASS** |
| `checks` | `> 99%` | `100%` (`10800 / 10800`) | **PASS** |
| Unexpected HTTP 5xx | `0` | `0` | **PASS** |

**Status Keseluruhan: PASS**

---

## 11. Perbandingan dengan Hasil Phase 3.4 (Dashboard 5 VUs)

| Metrik | Phase 3.4 (Dashboard 5 VUs) | Phase 3.5 (Finance 5 VUs) |
|---|---|---|
| Throughput (RPS) | `14.4 req/s` | `71.35 req/s` (~5× lebih tinggi) |
| Avg / p95 / p99 | `57.56 ms` / `89.05 ms` / `202.88 ms` | `17.09 ms` / `34.36 ms` / `65.96 ms` |
| Peak `open_connections` / `in_use` | `5` *(post-test)* | `6` / `5` *(68 sampel berkala)* |
| Error / 429 / 5xx | `0` | `0` |

Endpoint Finance (`list` + `detail` + `cash-accounts`) jauh lebih ringan daripada Dashboard karena hanya menjalankan 1–2 query per request HTTP (dibanding 19 query sequential pada Dashboard).

---

## 12. Bottleneck yang Teridentifikasi

- Tidak ditemukan bottleneck CPU, memory, DB pool, maupun rate limiter pada beban 5 VUs (`71.35 RPS`, `p95 34.36 ms`, `wait_count = 0`).
- `max` `443.07 ms` hanya terjadi pada fase `setup()` (`registerLoadTenant` Argon2id), sedangkan seluruh request VU loop di bawah `117 ms` (`max 116.26 ms`).

---

## 13. Rekomendasi Tahap Selanjutnya

1. **Aman untuk melanjutkan** ke skenario baseline read-only berikutnya (`reports.js`, `5vu`) atau mulai uji eskalasi VU bertahap (`10vu` -> `25vu`) setelah mendapat persetujuan Anda.
2. Pertahankan sampler DBPool berkala pada `run-k6.ps1` untuk memantau kapan `wait_count` mulai naik saat VU mendekati `25`.
