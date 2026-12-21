# Business Management SaaS

Platform SaaS berbasis web untuk UMKM yang menggabungkan **Point of Sale (POS)**, **Inventory Management**, dan **Financial Management** dalam arsitektur **Modular Monolith** (Golang + React TypeScript + MySQL 8.x).

## Prasyarat Development
- Go 1.24+
- Node.js 20+ & npm
- Docker & Docker Compose
- `golang-migrate` CLI (`go install -tags 'mysql' github.com/golang-migrate/migrate/v4/cmd/migrate@latest`)
- `sqlc` CLI (`go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest`)

## Setup Environment
1. Salin `.env.example` menjadi `.env`:
   ```bash
   cp .env.example .env
   ```
   Sesuaikan nilai password/secret di `.env` (jangan pernah commit file `.env`).
2. Salin `frontend/.env.example` menjadi `frontend/.env` jika menjalankan frontend secara lokal.

## Menjalankan Database (MySQL 8.x via Docker Compose)
```bash
docker compose up -d mysql
```
Periksa status health check hingga `healthy`:
```bash
docker compose ps
```

## Menjalankan Database Migration
```bash
# Naikkan semua migration
migrate -path backend/migrations -database "mysql://USER:PASSWORD@tcp(localhost:3306)/business_management" up

# Rollback 1 langkah migration terakhir
migrate -path backend/migrations -database "mysql://USER:PASSWORD@tcp(localhost:3306)/business_management" down 1
```
Atau gunakan `make migrate-up` / `make migrate-down`.

## Menjalankan Backend (Golang)
```bash
cd backend
go mod tidy
go run ./cmd/api
```
Backend akan berjalan di `http://localhost:8080`.
Health check: `GET http://localhost:8080/api/v1/health`

## Menjalankan Frontend (React + TypeScript)
```bash
cd frontend
npm install
npm run dev
```
Frontend akan berjalan di `http://localhost:5173`.

## Menjalankan Test
```bash
# Unit test backend
cd backend
go test -v ./internal/... ./pkg/...

# Integration test backend (membutuhkan MySQL aktif)
cd backend
go test -v -tags=integration ./tests/...
```

## Struktur Proyek
- `docs/` — Dokumentasi arsitektur, PRD, TDD, Database Design, ERD, API Spec, Business Rules, UI/UX, dan Roadmap.
- `backend/` — Backend Golang Modular Monolith.
- `frontend/` — Frontend React + TypeScript + Vite + Tailwind + shadcn/ui.
- `docker/` — Konfigurasi container pendukung.
- `scripts/` — Script utilitas development.
