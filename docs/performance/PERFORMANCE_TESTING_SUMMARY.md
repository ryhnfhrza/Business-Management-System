# Performance Testing Summary — Business Management SaaS

**Status Akhir:** `COMPLETE` (Baseline & Eskalasi s.d. 25 VUs selesai; `Phase 3.8C (50 VUs)` berstatus `DEFERRED / NOT REQUIRED`)  
**Target Environment:** Backend Go lokal (`http://127.0.0.1:18088`, `APP_ENV=test`), MySQL 8.0 (`business_management_test`), Runner Docker `grafana/k6:0.55.0`.

---

## 1. Executive Summary

Pengujian performa telah dilakukan secara bertahap dari baseline **5 VUs** hingga eskalasi **25 VUs** pada skenario read-only terisolasi (`business_management_test`):

- **Throughput:** Pada Mixed Workload, throughput VU loop meningkat linear dari `12.71 req/s` (`5 VUs`) -> `26.72 req/s` (`10 VUs`) -> **`63.78 req/s`** (`25 VUs`, `Total RPS = 60.68 req/s` termasuk `setup()`).
- **Latency (`p95` & `p99`):** Seluruh fase dan modul memenuhi SLO (`p95 < 500 ms`, `p99 < 1000 ms`). Pada beban puncak `25 VUs` Mixed Workload, agregat mencapai `p95 = 65.28 ms` dan `p99 = 105.51 ms` (modul terberat `dashboard`: `p95 = 93.45 ms`, `p99 = 134.40 ms`).
- **Error Rate & Reliability:** `0%` error rate, `0` HTTP 4xx/5xx/429, `0` timeout, dan `100%` checks passed di seluruh fase.
- **DB Connection Pool (`sql.DB.Stats()`):** Dengan batas `MaxOpenConns = 25`, penggunaan puncak pada `25 VUs` adalah `peak_open = 16`, `peak_in_use = 7`, dan **`wait_count = 0` (`wait_duration_ms = 0`)**. *(Catatan: pada Phase 3.1–3.3, metrik pool belum diekspos sehingga berstatus `NOT MEASURED`.)*
- **Backend & MySQL Resources:** Backend Go stabil (`Working Set` puncak `175.04 MiB`, post-test `26.37 MiB`, `0` crash). MySQL `kasir_mysql` mencapai puncak CPU `44.11%` pada `25 VUs` (memory `506.4 -> 571.1 MiB`, `RestartCount = 0`, `0` OOM).
- **Data Integrity:** Verifikasi baris tabel MySQL sebelum dan sesudah benchmark pada Phase 3.7, 3.8A, dan 3.8B membuktikan **0 operasi write** selama VU loop dan tidak ada kontaminasi data antar-tenant maupun antar-cabang.

---

## 2. Ringkasan Seluruh Fase (Phase 3.1 – Phase 3.8B)

| Fase | Skenario / Ruang Lingkup | VUs | Total Req / VU Req | Total RPS / VU RPS | Avg / p95 / p99 | Error | DB Pool (`open`/`in_use`/`wait`) | Status |
|---|---|---:|---:|---:|---:|---:|---|---|
| **3.1** | Health Check Baseline (`health-check.js`) | 5 | 2484 / 2483 | 20.67 / — | 4.75 / 11.42 / `NOT MEASURED` ms | 0% | `NOT MEASURED` | **PASS** |
| **3.2** | Products Read-Only Baseline (`products.js`) | 5 | 4290 / 4281 | 35.52 / — | 18.99 / 34.74 / 73.30 ms | 0% | `NOT MEASURED` | **PASS** |
| **3.3** | Dashboard Read-Only Baseline — data minimal | 5 | 920 / 911 | 7.60 / — | 60.78 / 101.91 / 179.63 ms | 0% | `NOT MEASURED` | **PASS** |
| **3.3A–D** | Audit & Implementasi Store Scope Dashboard & Finance | — | — | — | — | — | — | **PASS** |
| **3.4** | Dashboard Read-Only — data realistis ([laporan](PHASE_3_4_DASHBOARD_BASELINE.md)) | 5 | 1833 / 1650 | 14.40 / — | 57.56 / 89.05 / 202.88 ms | 0% | `5 / 0 / 0` *(post)* | **PASS** |
| **3.5** | Finance Read-Only ([laporan](PHASE_3_5_FINANCE_BASELINE.md)) | 5 | 9573 / 9360 | 71.35 / — | 17.09 / 34.36 / 65.96 ms | 0% | `6 / 5 / 0` *(68 sampel)* | **PASS** |
| **3.6** | Reports Read-Only ([laporan](PHASE_3_6_REPORTS_BASELINE.md)) | 5 | 6201 / 5874 | 44.90 / — | 42.05 / 109.00 / 286.33 ms | 0% | `6 / 5 / 0` *(69 sampel)* | **PASS** |
| **3.7** | Mixed Workload Baseline ([laporan](PHASE_3_7_MIXED_WORKLOAD_BASELINE.md)) | 5 | 1852 / 1525 | 14.17 / 12.71 | 33.61 / 87.50 / 139.20 ms | 0% | `5 / 3 / 0` *(66 sampel)* | **PASS** |
| **3.8A** | Mixed Workload Escalation ([laporan](PHASE_3_8A_MIXED_WORKLOAD_10VU.md)) | 10 | 4602 / 4275 | 26.81 / 26.72 | 29.76 / 68.55 / 115.96 ms | 0% | `10 / 6 / 0` *(59 sampel)* | **PASS** |
| **3.8B** | Mixed Workload Escalation ([laporan](PHASE_3_8B_MIXED_WORKLOAD_25VU.md)) | 25 | 11808 / 11481 | 60.68 / 63.78 | 27.91 / 65.28 / 105.51 ms | 0% | `16 / 7 / 0` *(67 sampel)* | **PASS** |

*Catatan Definisi RPS:* `VU RPS = VU requests / durasi VU stage`; `Total RPS = total requests (setup + VU) / total durasi pengukuran k6 (setup + VU stage)`.

---

## 3. Roadmap & Keputusan Penutupan

- **Phase 3.8A (10 VUs):** `PASS`
- **Phase 3.8B (25 VUs):** `PASS`
- **Phase 3.8C (50 VUs):** `DEFERRED / NOT REQUIRED` — eskalasi dihentikan pada 25 VUs sesuai keputusan operasional karena seluruh target SLO telah tercapai dengan margin besar dan tanpa antrean koneksi database (`wait_count = 0`).
- **Performance Testing Baseline:** `COMPLETE`

---

## 4. Daftar Artefak Hasil (`tests/load/results/`)

- `health-check_5vu_2026-12-29T15-18-56-143Z.json`
- `products_5vu_2026-12-29T15-24-08-868Z.json`
- `dashboard_5vu_2026-12-29T15-34-58-094Z.json`
- `dashboard_5vu_2026-12-29T16-07-30-981Z.json`
- `finance_5vu_2026-12-29T16-13-56-888Z.json`
- `reports_5vu_2026-12-29T16-19-36-593Z.json`
- `mixed-workload_5vu_2026-12-29T16-24-56-593Z.json`
- `mixed-workload_10vu_2026-12-29T16-58-14-377Z.json`
- `mixed-workload_25vu_2026-12-29T17-04-46-364Z.json`
