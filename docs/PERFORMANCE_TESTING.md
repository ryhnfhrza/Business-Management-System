# Performance & Load Testing Guide — Business Management SaaS

Dokumen ini menjelaskan arsitektur, aturan keamanan, skenario, metrik, serta batasan framework load testing berbasis **Grafana k6** (`grafana/k6:0.55.0`) untuk proyek **Business Management SaaS**.

---

## 1. Tujuan & Ruang Lingkup

Load testing digunakan untuk mengukur kapasitas aktual backend pada lingkungan test terisolasi (`business_management_test`), meliputi:
- Throughput (`http_reqs` / RPS) dan latensi (`p50`, `p90`, `p95`, `p99`, `max`).
- Titik saturasi CPU, memory, dan connection pool MySQL (`MaxOpenConns=25`).
- Perilaku rate limiter per-process (`429 Too Many Requests`).
- Integritas transaksi `FOR UPDATE` pada POS checkout saat ada konkurensi.

> **Penting:** Dokumen ini menjelaskan infrastruktur pengujian. Belum ada angka kapasitas yang diklaim sebelum benchmark dijalankan dan diukur.

---

## 2. Keamanan & Isolasi Database

Seluruh eksekusi melalui [`tests/load/run-k6.ps1`](../tests/load/run-k6.ps1) dan [`tests/load/config/env.js`](../tests/load/config/env.js) memberlakukan guard berlapis:

1. **Pinned Docker Image:** Menggunakan `grafana/k6:0.55.0` (dilarang menggunakan tag `latest`).
2. **File Environment Khusus:** Runner hanya membaca `.env.test` dan menolak `.env` utama atau file `.env.production*`.
3. **Environment Guard:** `APP_ENV` wajib bernilai `test`.
4. **Database Isolation:** `TEST_DATABASE_URL` wajib mengarah ke `business_management_test`.
5. **Target Allowlist:** Target default adalah `http://127.0.0.1:18088` (diterjemahkan menjadi `http://host.docker.internal:18088` di dalam container). Hanya `localhost`, `127.0.0.1`, atau URL staging yang diizinkan eksplisit via `-AllowedStagingUrl` yang diterima.
6. **Pre-Flight Backend Verification:** Sebelum k6 dijalankan, runner memanggil `GET /api/v1/health` dan memverifikasi bahwa `status == "ok"`, `env == "test"`, dan `database == "connected"`.
7. **Opt-in Ekstrem & Write:**
   - Skenario `pos-sales` dinonaktifkan secara default dan hanya berjalan jika `-AllowWriteBenchmark` (`ALLOW_WRITE_BENCHMARK=true`) diberikan.
   - Stage `100vu` hanya berjalan jika `-ConfirmHighLoad` (`CONFIRM_HIGH_LOAD=true`) diberikan.

---

## 3. Profil Beban (Stages)

Profil beban dipisah agar pengujian dapat dinaikkan bertahap dan aman (`tests/load/config/stages.js`):

| Stage | Target VUs | Ramp-Up | Steady State | Ramp-Down | Catatan |
|---|---|---|---|---|---|
| `5vu` | 5 | 30s | 1m | 30s | Baseline awal |
| `10vu` | 10 | 30s | 1m | 30s | Beban ringan |
| `25vu` | 25 | 30s | 2m | 30s | Mendekati batas `MaxOpenConns=25` |
| `50vu` | 50 | 45s | 1m30s | 45s | Stress menengah |
| `100vu` | 100 | 45s | 1m30s | 45s | High load (wajib `-ConfirmHighLoad`) |

---

## 4. Daftar Skenario

Seluruh kontrak endpoint mengacu langsung pada implementasi backend aktual (`backend/internal/app/router.go` dan handler masing-masing modul):

1. **`health-check.js`**: `GET /api/v1/health` (read-only baseline).
2. **`authentication.js`**: `POST /api/v1/auth/login`, `GET /api/v1/auth/me`, `POST /api/v1/auth/logout` dengan session cookie + `X-CSRF-Token`.
3. **`dashboard.js`**: `GET /api/v1/reports/dashboard` (menguji ~18 sequential queries pada dashboard).
4. **`products.js`**: `GET /api/v1/products`, `GET /api/v1/categories`, `GET /api/v1/inventory`.
5. **`reports.js`**: `GET /api/v1/reports/financial-summary`, `GET /api/v1/reports/sales`, `GET /api/v1/reports/analytics/products`.
6. **`pos-sales.js`**: `POST /api/v1/sales/checkout` dengan `idempotency_key` unik (nonaktif default; butuh `-AllowWriteBenchmark`).
7. **`mixed-workload.js`**: Campuran proporsional (read dashboard/products/reports + auth check).
8. **`rate-limit.js`**: Skenario standalone (`vus: 1, iterations: 1`) untuk memverifikasi respons `429` pada endpoint login tanpa mencemari metrik load test lain.

---

## 5. Metrik, Threshold & Status Observabilitas

### Metrik yang Tersedia (Measured saat Benchmark Berjalan)
- `http_req_duration`: `p(95) < 500ms`, `p(99) < 1000ms` (kecuali `reports` & `authentication` Argon2id yang memiliki budget lebih longgar).
- `http_req_failed`: `< 1%` (untuk skenario `rate-limit`, fokus pada `unexpected_5xx_count == 0`).
- `checks`: `> 99%`.
- Custom counters: `http_429_count`, `http_timeout_count`, `unexpected_5xx_count`.
- Snapshot resource container: `docker stats --no-stream` sebelum & sesudah eksekusi.

### Metrik yang Belum Tersedia (NOT MEASURED)
Hasil audit read-only pada `backend/internal/health/service.go` dan seluruh package Go menunjukkan bahwa `sql.DB.Stats()` **belum diekspos** oleh backend. Oleh karena itu, metrik berikut berstatus **NOT MEASURED** pada summary JSON:
- `sql.DB.Stats()` (`open_connections`, `in_use`, `idle`, `wait_count`, `wait_duration`).
- MySQL slow query log.

**Rekomendasi Observabilitas Minimal (Belum Diimplementasikan):**
Jika disetujui pada fase berikutnya, metrik `db.Stats()` (`OpenConnections`, `InUse`, `Idle`, `WaitCount`, `WaitDuration`) dapat ditambahkan secara aman ke endpoint internal/health khusus `APP_ENV != production` atau endpoint metrics yang terlindungi.

---

## 6. Cara Membaca Hasil

Setiap eksekusi menghasilkan file JSON bertimestamp di `tests/load/results/<scenario>-<stage>-<timestamp>-summary.json` (di-ignore oleh `.gitignore` agar hasil lokal tidak mencemari repository). Periksa:
1. `http_metrics.latency_ms.p95` dan `p99`: apakah masih di bawah threshold.
2. `http_metrics.failed_rate` & `custom_metrics.unexpected_5xx_count`: pastikan `0` untuk 5xx.
3. `custom_metrics.http_429_count`: pastikan rate limiter tidak memblokir traffic normal pada skenario non-rate-limit.
4. `docker-stats.txt`: cek lonjakan CPU / RAM backend & MySQL.

---

## 7. Batasan Benchmark Lokal & Perbedaan dengan Mitigasi DDoS

- **Batasan Lokal:** Menjalankan k6, backend Go, dan MySQL di satu mesin Windows menyebabkan CPU/RAM/disk contention antar proses, sehingga hasil lokal tidak merepresentasikan kapasitas server produksi terdedikasi.
- **Load Testing vs DDoS Mitigation:** Load testing bertujuan mengukur kapasitas aplikasi yang sah (`authenticated business traffic`, `DB pool`, `Argon2id CPU`, `FOR UPDATE lock`). Mitigasi DDoS volumetrik (SYN flood, L7 botnet) ditangani di layer edge/WAF/CDN/reverse-proxy, bukan dengan menembak backend lokal menggunakan k6.

---

## 8. Status & Penutupan Roadmap Performance Testing

- **Phase 3.1 – 3.7 (Baseline 5 VUs):** `PASS`
- **Phase 3.8A (10 VUs):** `PASS`
- **Phase 3.8B (25 VUs):** `PASS`
- **Phase 3.8C (50 VUs):** `DEFERRED / NOT REQUIRED`
- **Performance Testing Baseline:** `COMPLETE`

Lihat ringkasan lengkap seluruh fase di [`docs/performance/PERFORMANCE_TESTING_SUMMARY.md`](performance/PERFORMANCE_TESTING_SUMMARY.md).
