# Load Testing Suite (`tests/load`)

Framework load testing berbasis **Grafana k6** (pinned Docker image `grafana/k6:0.55.0`) untuk **Business Management SaaS**.

## Struktur Direktori

```text
tests/load/
├── config/
│   ├── env.js          # Guard environment (APP_ENV=test, business_management_test, localhost/staging)
│   ├── stages.js       # Profil beban terpisah: 5vu, 10vu, 25vu, 50vu, 100vu
│   └── thresholds.js   # SLO thresholds (p95 < 500ms, p99 < 1000ms, error rate < 1%)
├── helpers/
│   ├── auth.js         # Health verification, tenant registration, login/logout, cookie jar
│   ├── data.js         # Fixture generator terisolasi (uniqueId, seedReadFixtures, seedPosFixtures)
│   ├── http.js         # Wrapper HTTP + X-Business-ID + X-CSRF-Token + custom metrics (429/timeout/5xx)
│   └── summary.js      # Export summary JSON bertimestamp tanpa credential
├── scenarios/
│   ├── health-check.js
│   ├── authentication.js
│   ├── dashboard.js
│   ├── products.js
│   ├── reports.js
│   ├── pos-sales.js    # Write benchmark (nonaktif default; wajib -AllowWriteBenchmark)
│   ├── mixed-workload.js
│   └── rate-limit.js   # Skenario standalone verifikasi rate limiter
├── results/
│   ├── .gitkeep
│   └── example-summary.json
├── run-k6.ps1          # Runner PowerShell dengan guard & pre-flight health check
└── README.md
```

## Cara Menjalankan (Setelah Backend Test Siap)

1. Pastikan backend berjalan di `http://127.0.0.1:18088` dengan `APP_ENV=test` dan database `business_management_test`.
2. Jalankan melalui PowerShell runner:

```powershell
# Baseline 5 VU (read-only)
.\tests\load\run-k6.ps1 -Scenario health-check -Stage 5vu

# Dashboard 10 VU
.\tests\load\run-k6.ps1 -Scenario dashboard -Stage 10vu

# Write benchmark POS (butuh opt-in eksplisit)
.\tests\load\run-k6.ps1 -Scenario pos-sales -Stage 5vu -AllowWriteBenchmark

# High load 100 VU (butuh konfirmasi eksplisit)
.\tests\load\run-k6.ps1 -Scenario products -Stage 100vu -ConfirmHighLoad
```

Lihat dokumentasi lengkap di [`docs/PERFORMANCE_TESTING.md`](../../docs/PERFORMANCE_TESTING.md).
