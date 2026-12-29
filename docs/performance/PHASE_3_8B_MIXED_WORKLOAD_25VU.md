# Phase 3.8B — Mixed Workload Load Escalation (25 VUs)

Tanggal eksekusi: `2026-12-29T17:04:46Z` (`2026-12-30 00:04 WIB`)  
Target: `http://127.0.0.1:18088` (`http://host.docker.internal:18088` dari container k6)  
Runner: `grafana/k6:0.55.0`

---

## 1. Pre-Flight Verification

- **Environment & Database Isolation:** `APP_ENV=test`, `TEST_DATABASE_URL` dari `.env.test` mengarah ke `business_management_test` (`49` tabel).
- **Pre-flight Health:** `GET /api/v1/health` -> `status=ok`, `env=test`, `database=connected`.
- **Stage `25vu` (`tests/load/config/stages.js`):** Ramp-up `30s` (0 -> 25 VUs), steady-state `2m0s` (25 VUs), ramp-down `30s` (25 -> 0 VUs). Total durasi VU loop = `3m0s` (`180 s`).
- Tidak ada proses benchmark lain berjalan bersamaan; tidak ada operasi write di dalam VU loop.

---

## 2. Distribusi Workload & Konfigurasi

Menggunakan `tests/load/scenarios/mixed-workload.js` dengan tenant terisolasi `load_mix_v2_*` (`setup()` membuat 2 cabang, 5 produk + stok, 100 sales, 100 incomes, 100 expenses = `327` setup requests):

| Modul | Target Bobot | VU Requests | Porsi Aktual |
|---|---:|---:|---:|
| `dashboard` | 20% | 2283 | 19.89% |
| `products` | 20% | 2305 | 20.08% |
| `inventory` | 15% | 1768 | 15.40% |
| `finance` | 20% | 2329 | 20.29% |
| `reports` | 25% | 2796 | 24.35% |
| **Total VU Loop** | **100%** | **11481** | **100%** |

---

## 3. Konsistensi Perhitungan RPS & Denominator

- **Setup requests (terpisah):** `327` requests dijalankan selama fase `setup()` (`~14.6 s` sebelum VU stage dimulai).
- **VU requests (murni loop):** `11481` requests dijalankan selama VU stage `3m0s` (`180.0 s`).
- **Total measurement duration (`setup + VU stage`):** `14.6 s + 180.0 s = 194.6 s` (`testRunDurationMs` internal k6).
- **Rumus & Hasil:**
  - **`VU RPS`** = `VU requests / VU stage duration` = `11481 / 180.0 s` = **`63.78 req/s`**.
  - **`Total RPS`** = `Total requests / Total measurement duration` = `11808 / 194.6 s` = **`60.68 req/s`** (angka resmi `http_reqs.rate` dari k6; bukan `11808 / 180 = 65.60 req/s` karena `327` setup requests tidak dieksekusi di dalam jendela `180 s` VU stage).
- **Latency per modul (`endpoint_*_duration`):** murni VU loop (`11481` req, tidak mencakup `setup()`).
- **Latency agregat (`http_req_duration`):** mencakup `setup()` (`327` req, termasuk `registerLoadTenant` Argon2id `max 428.84 ms`) + `11481` VU req.

---

## 4. Monitoring & Metrics

### A. HTTP Performance (Per Modul & Agregat)

Berdasarkan `tests/load/results/mixed-workload_25vu_2026-12-29T17-04-46-364Z.json`:

| Kategori / Modul | Requests | Error Rate | Avg | Med | p90 | p95 | p99 | Max |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| **Agregat (`setup + VU`)** | 11808 | 0% | 27.91 ms | 21.16 ms | 52.54 ms | 65.28 ms | 105.51 ms | 428.84 ms |
| `dashboard` *(VU)* | 2283 | 0% | 53.55 ms | 48.03 ms | 77.86 ms | 93.45 ms | 134.40 ms | 174.28 ms |
| `products` *(VU)* | 2305 | 0% | 17.38 ms | 13.93 ms | 29.13 ms | 36.84 ms | 57.48 ms | 95.69 ms |
| `inventory` *(VU)* | 1768 | 0% | 17.25 ms | 14.30 ms | 27.93 ms | 34.77 ms | 56.34 ms | 110.81 ms |
| `finance` *(VU)* | 2329 | 0% | 19.36 ms | 16.15 ms | 31.21 ms | 39.23 ms | 58.42 ms | 105.56 ms |
| `reports` *(VU)* | 2796 | 0% | 27.59 ms | 23.87 ms | 42.17 ms | 50.09 ms | 84.58 ms | 127.83 ms |

- **Reliability:** `HTTP 4xx = 0`, `HTTP 5xx = 0`, `HTTP 429 = 0`, `Timeout = 0`, `Checks = 11481 / 11481` (`100%`, `0` failed).

### B. Database Connection Pool (`67` Sampel Berkala Setiap 2 Detik)

Sumber: `tests/load/results/mixed-workload-25vu-20261230-000128-dbpool-samples.jsonl`:

| Metrik Pool | Pre-Test | Peak Selama 25 VUs | Post-Test |
|---|---:|---:|---:|
| `max_open_connections` | `25` | `25` | `25` |
| `open_connections` | `1` | **`16`** | `10` |
| `in_use` | `0` | **`7`** | `0` |
| `idle` | `1` | **`10`** | `10` |
| `wait_count` | `0` | **`0`** | `0` |
| `wait_duration_ms` | `0` | **`0`** | `0` |

### C. System Resources (`33` Sampel Berkala)

Sumber: `tests/load/results/mixed-workload-25vu-20261230-000128-resource-samples.jsonl` & `mixed-workload-25vu-20261230-000128-docker-stats.txt`:
- **Backend API (`api` PID `117600`, Go lokal):**
  - CPU time: `42.84 s` (delta selama eksekusi `3m22s`)
  - Peak Working Set: `175.04 MiB` | Post-test Working Set: `26.37 MiB` (`0` crash/restart)
- **MySQL (`kasir_mysql` container):**
  - Peak CPU: **`44.11%`** | Post-test CPU: `4.18%` (pre-test: `0.89%`)
  - Memory: `506.4 MiB` (pre-test) -> `571.1 MiB` (post-test) / `9.569 GiB`
  - `RestartCount = 0`, `0` OOM

---

## 5. Threshold dan Stop Conditions

- **Seluruh Threshold (`p95 < 500 ms`, `p99 < 1000 ms`, `error < 1%`, `checks > 99%`, `5xx = 0`):** **PASS** (agregat dan seluruh 5 modul).
- **Stop Conditions:** Tidak ada yang terpicu.

---

## 6. Data Integrity Verification

| Tabel / Metrik DB | Pre-Test | Post-Test | Delta | Penjelasan |
|---|---:|---:|---:|---|
| `sales` | 907 | 1007 | `+100` | Tepat `100` transaksi dari `setup()` |
| `incomes` | 622 | 722 | `+100` | Tepat `100` pemasukan dari `setup()` |
| `expenses` | 668 | 768 | `+100` | Tepat `100` pengeluaran dari `setup()` |
| `inventories` | 759 | 769 | `+10` | `2` cabang × `5` produk dari `setup()` |
| `stock_movements` | 1698 | 1808 | `+110` | `10` stock-in + `100` sales dari `setup()` |
| `SUM(cash_accounts.current_balance)` | 184135000 | 184135000 | `0` | Tidak ada mutasi saldo |
| `account_mutations` | 890 | 890 | `0` | Tidak ada mutasi akun |

**Kesimpulan Integritas:** **0 operasi write** terjadi selama VU loop; data tenant lain tidak tersentuh.

---

## 7. Perbandingan Benchmark (5 VUs vs 10 VUs vs 25 VUs)

| Metrik | Phase 3.7 (5 VUs) | Phase 3.8A (10 VUs) | Phase 3.8B (25 VUs) | Tren |
|---|---:|---:|---:|---|
| **VU Requests (`durasi stage`)** | `1525` (`120 s`) | `4275` (`160 s`) | `11481` (`180 s`) | `+653%` vs 5 VU |
| **VU RPS** | `12.71 req/s` | `26.72 req/s` | **`63.78 req/s`** | Scaling hampir **linear** (`5.02×` untuk `5×` VUs) |
| **Total RPS (termasuk `setup`)** | `14.17 req/s` | `26.81 req/s` | **`60.68 req/s`** | Scaling linear |
| **Agregat Avg / p95 / p99** | `33.61 / 87.50 / 139.20 ms` | `29.76 / 68.55 / 115.96 ms` | **`27.91 / 65.28 / 105.51 ms`** | Stabil & rendah |
| **`dashboard` Avg / p95 / p99** | `61.89 / 127.35 / 224.06 ms` | `55.32 / 104.52 / 168.58 ms` | **`53.55 / 93.45 / 134.40 ms`** | Tidak ada degradasi |
| **`reports` Avg / p95 / p99** | `35.70 / 85.58 / 125.50 ms` | `30.14 / 64.96 / 101.71 ms` | **`27.59 / 50.09 / 84.58 ms`** | Tidak ada degradasi |
| **Error Rate** | `0%` | `0%` | `0%` | Bersih |
| **Peak DB Pool (`open` / `in_use` / `wait`)** | `5 / 3 / 0` | `10 / 6 / 0` | **`16 / 7 / 0`** | `64%` max pool, `0` antrean |
| **Backend CPU Time** | `8.47 s` | `17.64 s` | **`42.84 s`** | Naik `~2.43×` dari 10 VU |
| **MySQL Peak CPU** | — *(0.75% post)* | `23.78%` | **`44.11%`** | Naik `~1.85×` dari 10 VU |

### Analisis Scaling & Bottleneck
1. **Linear Throughput Scaling:** Dari 5 VUs (`12.71 VU RPS`) -> 10 VUs (`26.72 VU RPS`) -> 25 VUs (`63.78 VU RPS`), throughput meningkat secara linear (`5.02×` pada beban `5×` lipat) karena `sleep(0.3)` per iterasi + latensi rata-rata `< 30 ms` membuat koneksi DB cepat dikembalikan ke pool.
2. **DB Pool Belum Terjadi Antrean:** Pada `63.78 VU RPS`, `peak_open = 16` dan `peak_in_use = 7` dari batas `MaxOpenConns = 25` (`wait_count = 0`).
3. **Kenaikan CPU MySQL (`44.11%`):** Ini merupakan sinyal awal bahwa jika beban dinaikkan ke **50 VUs** (`~120+ RPS`), CPU MySQL lokal (berbagi mesin dengan backend & k6) serta query sequential `dashboard` (`avg 53.55 ms`) berpotensi mulai mendekati saturasi CPU/pool.

---

## 8. Artefak Benchmark

- JSON Summary: `tests/load/results/mixed-workload_25vu_2026-12-29T17-04-46-364Z.json`
- DBPool Samples: `tests/load/results/mixed-workload-25vu-20261230-000128-dbpool-samples.jsonl`
- Resource Samples: `tests/load/results/mixed-workload-25vu-20261230-000128-resource-samples.jsonl`
- Docker & DBPool Snapshot: `tests/load/results/mixed-workload-25vu-20261230-000128-docker-stats.txt`

---

## 9. Keputusan Akhir

**Keputusan: PASS — Aman untuk mempertimbangkan eskalasi berikutnya (50 VUs) jika disetujui.**  
Seluruh threshold terlampaui dengan margin besar (`p95 65.28 ms < 500 ms`, `error 0%`, `wait_count = 0`, `RestartCount = 0`), namun **MySQL Peak CPU sudah mencapai `44.11%`** pada lingkungan lokal sehingga eskalasi ke `50vu` harus tetap menggunakan stop-condition yang ketat.
