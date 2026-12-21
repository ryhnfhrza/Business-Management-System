# TECHNICAL DESIGN DOCUMENT (TDD)
# Business Management SaaS
### POS, Inventory, and Financial Management Platform

**Document Version:** 1.0  
**Status:** Technical Design Draft  
**Based on:** Business Management SaaS PRD v1.0  
**Backend:** Golang  
**Frontend:** React + TypeScript  
**Database:** MySQL 8.x  
**Architecture:** Modular Monolith  
**API Style:** REST API

---

# 1. Technical Overview

## 1.1. Project Description

Business Management SaaS adalah aplikasi berbasis web untuk membantu UMKM mengelola aktivitas bisnis dalam satu platform.

Aplikasi memiliki beberapa modul utama:

1. Authentication and Authorization.
2. Multi-Tenant Business Management.
3. Store Management.
4. Product Management.
5. Inventory Management.
6. Point of Sale (POS).
7. Transaction Management.
8. Manual Payment Recording.
9. Income Management.
10. Expense Management.
11. Financial Overview.
12. Dashboard and Reporting.
13. Customer Management.
14. Employee Management.
15. Audit Log.
16. Platform Administration.

Aplikasi dibangun menggunakan pendekatan Modular Monolith. Seluruh modul berada dalam satu backend application, tetapi memiliki tanggung jawab dan batasan masing-masing.

## 1.2. Technical Objectives

Tujuan teknis:

- Menghasilkan aplikasi yang mudah dikembangkan dan dipelihara.
- Memisahkan business logic dari HTTP handler.
- Memastikan konsistensi data transaksi dan stok.
- Memastikan isolasi data antarbisnis.
- Menyediakan API yang konsisten.
- Memudahkan frontend mengonsumsi API.
- Mendukung pengembangan fitur secara bertahap.
- Menghindari kompleksitas microservices pada tahap awal.

## 1.3. Development Principles

Semua developer harus mengikuti prinsip berikut:

1. Backend menjadi sumber kebenaran data.
2. Semua validasi penting dilakukan di backend.
3. Setiap modul memiliki tanggung jawab yang jelas.
4. Business logic tidak boleh diletakkan di HTTP handler.
5. Database transaction digunakan untuk operasi yang membutuhkan konsistensi.
6. Setiap perubahan stok harus memiliki stock movement.
7. Setiap transaksi menyimpan snapshot harga dan harga modal.
8. Setiap data bisnis harus memiliki batasan tenant.
9. Operasi penting harus memiliki audit trail.
10. Jangan mengimplementasikan fitur di luar scope tanpa persetujuan perubahan requirement.

---

# 2. Technology Stack

## 2.1. Backend

| Teknologi | Fungsi |
|---|---|
| Golang | Backend programming language |
| Chi Router | HTTP routing |
| MySQL Driver | Koneksi database |
| sqlc | Type-safe SQL query generation |
| golang-migrate | Database migration |
| Validator | Validasi request |
| Server-side Session | Authentication via HttpOnly Cookie + DB |
| Argon2id | Password hashing |
| Zap atau slog | Structured logging |
| Swagger / OpenAPI | API documentation |
| Testify | Testing |

**Rekomendasi:** Gunakan `database/sql` dengan `sqlc` agar developer dapat memahami SQL secara langsung dan memiliki kontrol yang baik terhadap query.

GORM boleh digunakan jika tim lebih familiar, tetapi jangan mencampur GORM dan sqlc secara sembarangan dalam satu modul.

## 2.2. Frontend

| Teknologi | Fungsi |
|---|---|
| React | UI library |
| TypeScript | Type safety |
| Vite | Build tool |
| React Router | Routing |
| TanStack Query | Server state |
| Zustand | Client state |
| React Hook Form | Form management |
| Zod | Client-side validation |
| Tailwind CSS | Styling |
| shadcn/ui | UI components |
| Recharts | Data visualization |
| Axios atau Fetch | HTTP client |

## 2.3. Database

**MySQL 8.x dengan InnoDB.**

Alasan:
- Mendukung transaksi database.
- Mendukung foreign key.
- Mendukung row-level locking.
- Cocok untuk aplikasi transaksi.
- Familiar untuk pengembangan backend Go.

Ketentuan:
- Semua tabel transaksional menggunakan InnoDB.
- Gunakan utf8mb4.
- Gunakan UTC untuk penyimpanan waktu.
- Gunakan DECIMAL untuk quantity yang dapat berbentuk pecahan.
- Gunakan BIGINT untuk nominal uang Rupiah.
- Gunakan foreign key untuk menjaga integritas data.
- Gunakan migration untuk setiap perubahan schema.

## 2.4. Infrastructure

| Teknologi | Fungsi | Prioritas |
|---|---|---|
| Docker | Containerization | Wajib |
| Docker Compose | Local development | Wajib |
| Redis | Cache / background queue | Opsional MVP |
| S3-compatible Storage | Penyimpanan gambar | Dibutuhkan saat upload diaktifkan |
| Nginx | Reverse proxy | Deployment |
| GitHub Actions | CI/CD | Setelah fondasi stabil |
| Prometheus | Metrics | Lanjutan |
| Grafana | Monitoring | Lanjutan |

Redis tidak wajib digunakan sejak hari pertama. Jangan menambahkan Redis hanya karena aplikasi menggunakan arsitektur SaaS.

---

# 3. System Architecture

## 3.1. Architecture Pattern

Gunakan Modular Monolith.

Backend tetap satu aplikasi, tetapi modul dipisahkan berdasarkan domain bisnis.

Contoh:

- Product Module tidak mengelola transaksi penjualan.
- POS Module bertanggung jawab terhadap proses checkout.
- Inventory Module bertanggung jawab terhadap perubahan stok.
- Finance Module bertanggung jawab terhadap pencatatan keuangan.
- Auth Module bertanggung jawab terhadap autentikasi.
- Authorization Module bertanggung jawab terhadap pemeriksaan akses.

Modul boleh berkomunikasi melalui service atau interface yang didefinisikan dengan jelas.

Hindari modul saling mengakses tabel internal modul lain tanpa batasan.

## 3.2. High-Level Architecture

```text
                  USER
                   |
                   v
          React + TypeScript
                   |
                   | HTTPS / REST API
                   |
                   v
          Golang HTTP Application
                   |
          Middleware Layer
                   |
       +-----------+-----------+
       |           |           |
       v           v           v
     Auth       Tenant       RBAC
       |           |           |
       +-----------+-----------+
                   |
             Module Layer
                   |
    +--------------+--------------+
    |              |              |
    v              v              v
  Product       Inventory         POS
    |              |              |
    +--------------+--------------+
                   |
    +--------------+--------------+
    |              |              |
    v              v              v
 Transaction     Finance        Report
                   |
                   v
                MySQL
                   |
          +--------+--------+
          |                 |
          v                 v
        Redis          Object Storage
       Optional           Images
```

Redis dan object storage adalah komponen pendukung, bukan tempat menyimpan sumber kebenaran transaksi.

## 3.3. Request Lifecycle

Setiap request API mengikuti alur:

1. Client mengirim HTTP request.
2. Router menentukan endpoint.
3. Middleware memeriksa request.
4. Authentication memeriksa identitas pengguna.
5. Tenant middleware menentukan konteks bisnis.
6. Authorization memeriksa permission.
7. Handler membaca dan memvalidasi DTO.
8. Service menjalankan business logic.
9. Repository melakukan operasi database.
10. Handler mengirim response standar.

Contoh:

```text
POST /api/v1/products

Request
   |
Router
   |
Authentication Middleware
   |
Tenant Context Middleware
   |
Authorization Middleware
   |
Product Handler
   |
Product Service
   |
Product Repository
   |
MySQL
   |
JSON Response
```

---

# 4. Multi-Tenant Architecture

## 4.1. Tenant Concept

Aplikasi menggunakan shared database dan shared schema.

Artinya, seluruh bisnis menggunakan database yang sama, tetapi data dipisahkan berdasarkan tenant.

Contoh:

```text
Business A
  - User A
  - Product A
  - Store A
  - Transaction A

Business B
  - User B
  - Product B
  - Store B
  - Transaction B
```

Data Business A tidak boleh diakses oleh Business B.

## 4.2. Tenant Identification

Gunakan tenant context yang berasal dari membership pengguna yang telah terautentikasi.

Untuk aplikasi web:

- Pengguna login.
- Pengguna memilih bisnis.
- Frontend mengirim identitas bisnis aktif melalui header `X-Business-ID`.
- Backend memverifikasi membership pengguna terhadap bisnis tersebut.
- Backend menyimpan business context ke request context.
- Seluruh service menerima konteks tersebut.

Contoh:

```http
GET /api/v1/products
Cookie: session_id=<session-token>
X-CSRF-Token: <csrf-token>
X-Business-ID: <business-id>
```

Header tersebut bukan bukti kepemilikan bisnis. Backend harus memeriksa membership setiap kali konteks bisnis ditentukan.

## 4.3. Tenant Validation

Setiap query yang mengakses data bisnis wajib menggunakan business_id dari konteks yang sudah divalidasi.

Contoh:

```sql
SELECT *
FROM products
WHERE id = ?
AND business_id = ?;
```

Jangan menggunakan:

```sql
SELECT *
FROM products
WHERE id = ?;
```

untuk endpoint yang mengakses data bisnis tanpa pemeriksaan kepemilikan tambahan.

## 4.4. Tenant Isolation Rules

1. User harus memiliki membership aktif.
2. User hanya dapat mengakses business yang diikutinya.
3. Setiap store harus terhubung ke business.
4. Setiap transaksi harus memiliki business_id.
5. Setiap produk harus memiliki business_id.
6. Semua query data bisnis harus memiliki tenant filter.
7. Semua relasi antarentitas harus diperiksa konsistensi business_id-nya.
8. Super Admin menggunakan jalur otorisasi terpisah.

## 4.5. Business dan Tenant Relationship

Gunakan `businesses` sebagai profil bisnis dan `tenants` sebagai batas isolasi data.

Untuk versi awal:
- Satu tenant memiliki satu profil business.
- Satu business memiliki banyak store.
- Satu user dapat memiliki banyak membership.
- Satu membership menghubungkan user dengan satu business.

Dengan desain ini, platform dapat dikembangkan menjadi sistem multi-business yang lebih fleksibel tanpa mencampur data antarbisnis.

---

# 5. Backend Project Structure

Gunakan struktur berikut:

```text
backend/
│
├── cmd/
│   ├── api/
│   │   └── main.go
│   │
│   └── worker/              # Post-MVP (belum dibuat di MVP)
│       └── main.go
│
├── internal/
│   │
│   ├── auth/
│   │   ├── handler.go
│   │   ├── service.go
│   │   ├── repository.go
│   │   ├── model.go
│   │   └── dto.go
│   │
│   ├── user/
│   │
│   ├── tenant/
│   │
│   ├── business/
│   │
│   ├── membership/
│   │
│   ├── store/
│   │
│   ├── authorization/
│   │
│   ├── product/
│   │
│   ├── inventory/
│   │
│   ├── pos/
│   │
│   ├── transaction/
│   │
│   ├── payment/
│   │
│   ├── finance/
│   │
│   ├── customer/            # Post-MVP (opsional / Phase 8)
│   │
│   ├── supplier/            # Post-MVP (belum dibuat di MVP)
│   │
│   ├── purchase/            # Post-MVP (belum dibuat di MVP)
│   │
│   ├── employee/            # Post-MVP (belum dibuat di MVP)
│   │
│   ├── dashboard/
│   │
│   ├── report/
│   │
│   ├── notification/        # Post-MVP (belum dibuat di MVP)
│   │
│   ├── audit/
│   │
│   └── platform_admin/      # Post-MVP (belum dibuat di MVP)
│
├── pkg/
│   ├── database/
│   ├── logger/
│   ├── response/
│   ├── errors/
│   ├── validator/
│   ├── middleware/
│   ├── storage/
│   └── clock/
│
├── migrations/
│
├── queries/
│   ├── auth.sql
│   ├── business.sql
│   ├── product.sql
│   ├── inventory.sql
│   ├── pos.sql
│   └── finance.sql
│
├── api/
│   └── openapi.yaml
│
├── configs/
│
├── deployments/
│
├── scripts/
│
├── tests/
│
├── sqlc.yaml
├── go.mod
├── Dockerfile
├── docker-compose.yml
├── .env.example
└── README.md
```

## 5.1. Module Responsibilities

### Handler

Bertanggung jawab untuk:
- Membaca HTTP request.
- Membaca path dan query parameter.
- Membaca request body.
- Validasi format request.
- Memanggil service.
- Mengirim HTTP response.

Handler tidak boleh menjalankan business logic kompleks.

### Service

Bertanggung jawab untuk:
- Business logic.
- Validasi aturan bisnis.
- Memeriksa permission yang diperlukan.
- Mengatur proses antarrepository.
- Menjalankan database transaction melalui unit-of-work atau transaction manager.
- Memanggil service modul lain melalui interface yang jelas.

### Repository

Bertanggung jawab untuk:
- Query database.
- Insert data.
- Update data.
- Delete atau deactivate data.
- Mengambil data berdasarkan filter.
- Menggunakan transaction executor yang diberikan service.

### Model

Berisi representasi domain atau struktur data internal.

### DTO

Berisi struktur request dan response API.

Jangan mengembalikan model database secara langsung sebagai API response.

## 5.2. Module Dependency Rules

Contoh aturan:

```text
POS
 |
 +--> Product
 |
 +--> Inventory
 |
 +--> Payment
 |
 +--> Transaction
 |
 +--> Finance
 |
 +--> Audit
```

POS boleh menggunakan interface dari Inventory untuk memeriksa dan mengurangi stok.

Inventory tidak boleh bergantung pada POS.

Finance tidak boleh mengambil data dari handler POS. Gunakan service interface atau event internal yang terdefinisi.

Hindari circular dependency.

---

# 6. Frontend Project Structure

Gunakan struktur:

```text
frontend/
│
├── public/
│
├── src/
│   │
│   ├── app/
│   │   ├── router.tsx
│   │   ├── providers.tsx
│   │   └── query-client.ts
│   │
│   ├── components/
│   │   ├── ui/
│   │   ├── layout/
│   │   ├── forms/
│   │   ├── tables/
│   │   └── feedback/
│   │
│   ├── features/
│   │   ├── auth/
│   │   ├── dashboard/
│   │   ├── business/
│   │   ├── products/
│   │   ├── inventory/
│   │   ├── pos/
│   │   ├── transactions/
│   │   ├── finance/
│   │   ├── reports/
│   │   ├── customers/
│   │   ├── suppliers/
│   │   └── employees/
│   │
│   ├── hooks/
│   │
│   ├── lib/
│   │   ├── api-client.ts
│   │   ├── format-currency.ts
│   │   ├── format-date.ts
│   │   └── permissions.ts
│   │
│   ├── stores/
│   │   ├── auth-store.ts
│   │   └── business-store.ts
│   │
│   ├── types/
│   │
│   ├── utils/
│   │
│   ├── App.tsx
│   └── main.tsx
│
├── package.json
├── tsconfig.json
├── vite.config.ts
└── README.md
```

## 6.1. Feature Structure

Setiap feature sebaiknya memiliki struktur:

```text
products/
├── api/
│   └── product-api.ts
├── components/
│   ├── product-form.tsx
│   ├── product-table.tsx
│   └── product-filter.tsx
├── hooks/
│   └── use-products.ts
├── pages/
│   ├── product-list-page.tsx
│   ├── product-create-page.tsx
│   └── product-detail-page.tsx
├── schemas/
│   └── product-schema.ts
└── types/
    └── product.ts
```

## 6.2. State Management

Gunakan:
- TanStack Query untuk server state.
- Zustand untuk client state.
- React Hook Form untuk form.
- URL search params untuk filter yang perlu dipertahankan saat halaman di-refresh.

Contoh:

| Data | Pengelolaan |
|---|---|
| Product list | TanStack Query |
| Transaction history | TanStack Query |
| Current user | Auth store / query |
| Active business | Business store |
| POS cart | Zustand |
| Form input | React Hook Form |
| Filter pagination | URL search params |

Keranjang POS tidak perlu disimpan di database sebelum checkout pada MVP.

---

# 7. Database Design Standards

## 7.1. Naming Convention

Gunakan:
- Table: plural snake_case.
- Column: snake_case.
- Primary key: id.
- Foreign key: nama_entitas_id.
- Timestamp: created_at, updated_at.
- Status: status.

Contoh:

```text
products
product_categories
stock_movements
sale_items
expense_categories
```

## 7.2. Primary Key

Gunakan UUID untuk ID entitas yang terekspos melalui API.

Di MySQL dapat menggunakan `CHAR(36)` untuk implementasi yang sederhana dan mudah dibaca.

Developer dapat menggunakan UUID binary jika sudah memahami konversi dan query yang diperlukan.

Jangan mencampur format ID tanpa alasan.

## 7.3. Monetary Values

Semua nilai uang dalam versi awal menggunakan IDR.

Gunakan BIGINT untuk nominal Rupiah dalam satuan Rupiah penuh.

Contoh:

```text
Rp10.000 = 10000
Rp125.500 = 125500
```

Jangan menggunakan FLOAT atau DOUBLE untuk nominal transaksi.

## 7.4. Quantity

Gunakan DECIMAL(18,3) untuk quantity.

Contoh:
- 1 pcs.
- 2.500 kg.
- 0.500 liter.

## 7.5. Timestamps

Gunakan:
- created_at
- updated_at
- deleted_at jika diperlukan.

Simpan timestamp dalam UTC.

Tampilan tanggal dan jam harus menggunakan timezone yang dikonfigurasi untuk bisnis.

## 7.6. Status

Gunakan nilai status yang terdefinisi dan konsisten.

Contoh:

```text
ACTIVE
INACTIVE
COMPLETED
VOIDED
RECORDED
STOCK_IN
STOCK_OUT
SALE
SALE_VOID
ADJUSTMENT
```

Jangan menggunakan status berbeda untuk makna bisnis yang sama di modul berbeda tanpa alasan.

---

# 8. Database Domain Design

Bagian ini merupakan desain domain dan daftar kolom inti. Detail DDL, tipe data final, constraint, index, dan migration akan diselesaikan pada dokumen Database Schema terpisah.

## 8.1. Authentication

### users

Menyimpan identitas pengguna.

Kolom:
- id
- name
- email
- password_hash
- avatar_url
- status
- must_change_password
- email_verified_at
- created_at
- updated_at

Aturan:
- Email harus unik.
- Password wajib dalam bentuk hash menggunakan Argon2id.
- User yang dinonaktifkan tidak boleh login.
- Jika `must_change_password = true` (misalnya Cashier baru yang dibuatkan akun oleh Owner), user wajib mengganti password saat login pertama sebelum mengakses fitur bisnis.

### sessions

Menyimpan sesi login jika menggunakan server-side session.

Kolom:
- id
- user_id
- token_hash
- expires_at
- revoked_at
- created_at

Jangan menyimpan token session mentah jika dapat dihindari.

## 8.2. Tenant dan Business

### tenants

Kolom:
- id
- name
- status
- created_at
- updated_at

### businesses

Kolom:
- id
- tenant_id
- name
- category
- description
- phone
- email
- address
- logo_url
- currency
- timezone
- tax_percentage
- status
- created_at
- updated_at

Relasi:
- Satu tenant memiliki satu business pada versi awal.

### memberships

Kolom:
- id
- business_id
- user_id
- status
- created_at
- updated_at

Constraint:
- Kombinasi business_id dan user_id harus unik.

## 8.3. Role dan Permission

### roles

Kolom:
- id
- business_id
- name
- description
- is_system
- created_at

### permissions

Kolom:
- id
- code
- description

### role_permissions

Kolom:
- role_id
- permission_id

### membership_roles

Kolom:
- membership_id
- role_id

Permission menggunakan kode final MVP berikut:

```text
dashboard.view

business.view
business.manage

store.view
store.manage

member.view
member.manage

product.view
product.create
product.update
product.delete

inventory.view
inventory.stock_in
inventory.stock_out
inventory.adjust

pos.create

transaction.view_own
transaction.view_all
transaction.void

finance.view
income.create
income.update
income.void
expense.create
expense.update
expense.void

report.view
audit.view
```

Pada MVP, role bawaan hanya `OWNER` dan `CASHIER`. Owner memiliki akses penuh dalam business-nya, sedangkan Cashier menggunakan permission terbatas (`business.view`, `store.view`, `product.view`, `inventory.view`, `pos.create`, `transaction.view_own`).

## 8.4. Store

### stores

Kolom:
- id
- business_id
- name
- code
- address
- phone
- timezone
- is_primary
- status
- created_at
- updated_at

Constraint:
- Store code unik dalam satu business.
- Store harus terhubung ke business yang sama dengan pengguna yang mengaksesnya.

## 8.5. Product

### product_categories

Kolom:
- id
- business_id
- name
- description
- status
- created_at
- updated_at

### products

Kolom:
- id
- business_id
- category_id
- name
- sku
- barcode
- description
- image_url
- purchase_price
- selling_price
- unit
- minimum_stock
- status
- created_at
- updated_at

Constraint:
- SKU unik dalam business jika diisi.
- Barcode unik dalam business jika diisi.
- Harga tidak boleh negatif.
- Kategori harus berasal dari business yang sama.

## 8.6. Inventory

### inventories

Kolom:
- id
- business_id
- store_id
- product_id
- quantity
- updated_at

Constraint:
- Kombinasi store_id dan product_id harus unik.
- Product dan store harus berasal dari business yang sama.

### stock_movements

Kolom:
- id
- business_id
- store_id
- product_id
- movement_type
- quantity
- quantity_before
- quantity_after
- reference_type
- reference_id
- notes
- created_by
- created_at

Jenis movement:

```text
STOCK_IN
STOCK_OUT
SALE
SALE_VOID
ADJUSTMENT
```

Penyesuaian stok (*stock adjustment*) disimpan langsung pada tabel `stock_movements` dengan `movement_type = 'ADJUSTMENT'` dan alasan pada kolom `notes` (tidak menggunakan tabel `stock_adjustments` terpisah).

## 8.7. Sales dan Transaction

### sales

Kolom:
- id
- business_id
- store_id
- cashier_id
- customer_id
- transaction_number
- subtotal
- discount_amount
- tax_percentage_snapshot
- tax_amount
- grand_total
- status
- notes
- idempotency_key
- created_at
- updated_at
- voided_at
- voided_by
- void_reason

### sale_items

Kolom:
- id
- sale_id
- product_id
- product_name_snapshot
- sku_snapshot
- quantity
- selling_price_snapshot
- cost_price_snapshot
- discount_amount
- subtotal
- is_restocked
- created_at

Snapshot wajib disimpan agar laporan historis tidak berubah saat data produk berubah.

## 8.8. Payment Recording

### payment_methods

Kolom:
- id
- business_id
- code
- name
- status
- created_at

Contoh:

```text
CASH
BANK_TRANSFER
QRIS
DEBIT_CARD
E_WALLET
OTHER
```

### payments

Kolom:
- id
- business_id
- sale_id
- payment_method_id
- amount
- cash_received
- change_amount
- reference_number
- notes
- status
- received_by
- created_at

Payment pada versi awal merupakan pencatatan manual.

Tidak ada tabel gateway transaction, webhook event, atau subscription payment.

## 8.9. Finance

### income_categories

Kolom:
- id
- business_id
- name
- status
- created_at

### incomes

Kolom:
- id
- business_id
- store_id
- category_id
- income_number
- source_type
- amount
- description
- income_date
- status
- created_by
- created_at
- updated_at

Source type:

```text
MANUAL
```

Tabel `incomes` hanya menyimpan pemasukan manual/lain-lain. Pendapatan penjualan dihitung langsung dari tabel `sales`.

### expense_categories

Kolom:
- id
- business_id
- name
- status
- created_at

### expenses

Kolom:
- id
- business_id
- store_id
- category_id
- expense_number
- amount
- description
- expense_date
- payment_method
- attachment_url
- status
- created_by
- created_at
- updated_at

Pengeluaran yang dibatalkan tidak masuk ke laporan.

## 8.10. Customer

### customers

Kolom:
- id
- business_id
- name
- phone
- email
- address
- notes
- created_at
- updated_at

Pelanggan umum dapat diwakili oleh customer_id null pada transaksi.

## 8.11. Supplier dan Purchase

### suppliers

Kolom:
- id
- business_id
- name
- phone
- email
- address
- notes
- status
- created_at

### purchases

Kolom:
- id
- business_id
- store_id
- supplier_id
- purchase_number
- total_amount
- status
- received_at
- created_by
- created_at

### purchase_items

Kolom:
- id
- purchase_id
- product_id
- quantity
- purchase_price
- subtotal

Modul ini bukan syarat MVP.

## 8.12. Audit dan Notification

### audit_logs

Kolom:
- id
- business_id
- user_id
- action
- entity_type
- entity_id
- old_value
- new_value
- ip_address
- created_at

### notifications

Kolom:
- id
- business_id
- user_id
- title
- message
- type
- read_at
- created_at

---

# 9. Database Relationship

Relasi domain utama:

```text
users
  |
  | 1:N
  v
memberships
  |
  | N:1
  v
businesses
  |
  +-------------------+
  |                   |
  v                   v
stores              products
  |                   |
  |                   v
  |                categories
  |
  v
inventories
  |
  v
stock_movements


businesses
  |
  v
sales
  |
  +------------------+
  |                  |
  v                  v
sale_items         payments
  |
  v
products


businesses
  |
  +--------------------+
  |                    |
  v                    v
incomes              expenses
```

Ketentuan relasi:
- Semua relasi harus divalidasi.
- Foreign key tidak boleh menunjuk data bisnis lain.
- Gunakan constraint untuk mencegah data yatim.
- Jangan menghapus data transaksi secara permanen.

---

# 10. API Architecture

## 10.1. API Base URL

Development:

```text
http://localhost:8080/api/v1
```

Production:

```text
https://api.example.com/api/v1
```

## 10.2. HTTP Methods

| Method | Kegunaan |
|---|---|
| GET | Membaca data |
| POST | Membuat data atau menjalankan action |
| PUT | Mengganti seluruh representasi data |
| PATCH | Memperbarui sebagian data |
| DELETE | Menghapus atau menonaktifkan data sesuai kebijakan |

Untuk data historis, DELETE umumnya tidak digunakan. Gunakan deactivate, void, atau archive.

## 10.3. API Response Standard

Success response:

```json
{
  "success": true,
  "message": "Product created successfully",
  "data": {
    "id": "uuid",
    "name": "Coffee"
  }
}
```

Error response:

```json
{
  "success": false,
  "message": "Validation failed",
  "error": {
    "code": "VALIDATION_ERROR",
    "details": [
      {
        "field": "selling_price",
        "message": "Selling price must be greater than or equal to zero"
      }
    ]
  }
}
```

Pagination response:

```json
{
  "success": true,
  "data": [],
  "meta": {
    "page": 1,
    "limit": 20,
    "total": 100,
    "total_pages": 5
  }
}
```

## 10.4. HTTP Status Code

| Status | Kegunaan |
|---|---|
| 200 | Request berhasil |
| 201 | Resource berhasil dibuat |
| 204 | Berhasil tanpa response body |
| 400 | Request tidak valid |
| 401 | Belum terautentikasi |
| 403 | Tidak memiliki izin |
| 404 | Resource tidak ditemukan |
| 409 | Konflik data |
| 422 | Validasi business rule gagal |
| 429 | Terlalu banyak request |
| 500 | Internal server error |

## 10.5. Error Code Convention

Contoh:

```text
VALIDATION_ERROR
UNAUTHORIZED
FORBIDDEN
RESOURCE_NOT_FOUND
DUPLICATE_RESOURCE
INSUFFICIENT_STOCK
INVALID_PAYMENT_AMOUNT
TRANSACTION_ALREADY_VOIDED
BUSINESS_ACCESS_DENIED
STORE_ACCESS_DENIED
INTERNAL_SERVER_ERROR
```

Jangan mengirim stack trace atau detail database ke frontend.

## 10.6. Pagination

Endpoint list menggunakan parameter:

```text
?page=1&limit=20
```

Batas default:
- Page: 1.
- Limit: 20.
- Maximum limit: 100.

## 10.7. Filtering

Gunakan query parameter yang konsisten.

Contoh:

```text
GET /products?search=coffee&category_id=uuid&status=ACTIVE
```

Untuk rentang tanggal:

```text
GET /transactions?start_date=2026-12-01&end_date=2026-12-14
```

## 10.8. Authentication Strategy

Aplikasi web menggunakan **server-side session dengan cookie** (tanpa JWT di `localStorage`):

- Cookie `HttpOnly` (tidak dapat diakses JavaScript).
- Cookie `Secure` wajib aktif di production (HTTPS).
- Cookie `SameSite=Lax` (atau `None` + `Secure` jika domain frontend dan backend terpisah).
- Session ID disimpan dalam bentuk hash (SHA-256) di tabel `sessions`.
- Masa berlaku session (`SESSION_TTL_HOURS`, default 24 jam) dan dicabut saat logout (`revoked_at`).
- CSRF protection wajib aktif untuk request mutasi (menggunakan CSRF token pada cookie/header `X-CSRF-Token`).
- CORS dikonfigurasi ketat hanya untuk `FRONTEND_URL` yang ditentukan dengan `Access-Control-Allow-Credentials: true`.

Jangan menyimpan access token atau refresh token sensitif di `localStorage` atau `sessionStorage`.

---

# 11. API Module Endpoint Plan

Dokumen API Contract/OpenAPI akan menjelaskan request dan response lengkap. Daftar ini menjadi peta endpoint yang harus dikembangkan.

## 11.1. Authentication

```text
POST   /auth/register
POST   /auth/login
POST   /auth/logout
GET    /auth/me
PATCH  /auth/profile
POST   /auth/change-password
```

## 11.2. Business

```text
POST   /businesses
GET    /businesses
GET    /businesses/{business_id}
PATCH  /businesses/{business_id}
```

## 11.3. Membership

```text
GET    /businesses/{business_id}/members
POST   /businesses/{business_id}/members
PATCH  /businesses/{business_id}/members/{member_id}
DELETE /businesses/{business_id}/members/{member_id}
```

*(Catatan: `POST /businesses/{business_id}/members` digunakan Owner untuk membuat akun Cashier baru dengan nama, email, dan password sementara).*

## 11.4. Store

```text
POST   /stores
GET    /stores
GET    /stores/{store_id}
PATCH  /stores/{store_id}
```

## 11.5. Product

```text
POST   /products
GET    /products
GET    /products/{product_id}
PATCH  /products/{product_id}
DELETE /products/{product_id}
```

## 11.6. Category

```text
POST   /categories
GET    /categories
PATCH  /categories/{category_id}
DELETE /categories/{category_id}
```

## 11.7. Inventory

```text
GET    /inventory
GET    /inventory/{product_id}
POST   /inventory/stock-in
POST   /inventory/stock-out
POST   /inventory/adjustments
GET    /inventory/movements
```

## 11.8. POS dan Transaction

```text
GET    /pos/products
POST   /pos/checkout

GET    /transactions
GET    /transactions/{transaction_id}
POST   /transactions/{transaction_id}/void
```

## 11.9. Payment Recording

```text
GET    /payment-methods
```

Pembayaran transaksi dibuat sebagai bagian dari checkout (`POST /pos/checkout`) pada MVP. Tidak ada endpoint untuk memproses pembayaran melalui provider eksternal.

## 11.10. Finance

```text
GET    /finance/overview

GET    /income-categories
POST   /income-categories
PATCH  /income-categories/{category_id}

POST   /incomes
GET    /incomes
GET    /incomes/{income_id}
PATCH  /incomes/{income_id}
POST   /incomes/{income_id}/void

GET    /expense-categories
POST   /expense-categories
PATCH  /expense-categories/{category_id}

POST   /expenses
GET    /expenses
GET    /expenses/{expense_id}
PATCH  /expenses/{expense_id}
POST   /expenses/{expense_id}/void
```

## 11.13. Audit Log

```text
GET    /audit-logs
```

## 11.11. Reports

```text
GET    /reports/sales
GET    /reports/products
GET    /reports/inventory
GET    /reports/income
GET    /reports/expenses
GET    /reports/profit-loss
```

## 11.12. Dashboard

```text
GET    /dashboard/summary
GET    /dashboard/sales-chart
GET    /dashboard/top-products
GET    /dashboard/recent-transactions
GET    /dashboard/low-stock
```

---

# 12. Critical Business Logic Design

Bagian ini adalah bagian paling penting dalam implementasi.

## 12.1. Product Creation

Alur:

```text
Request
  |
Validate Input
  |
Validate Business Context
  |
Validate Category Ownership
  |
Check SKU Uniqueness
  |
Insert Product
  |
Return Product
```

Ketentuan:
- Business ID berasal dari tenant context.
- Jangan mempercayai business_id dari request body.
- Harga tidak boleh negatif.
- Produk dibuat dalam status ACTIVE secara default.

## 12.2. Stock In

Alur:

```text
Start Database Transaction
  |
Validate Product and Store
  |
Lock Inventory Row
  |
Read Current Quantity
  |
Calculate New Quantity
  |
Update Inventory
  |
Insert Stock Movement
  |
Commit
```

Jika salah satu langkah gagal, rollback seluruh operasi.

Jika inventory belum ada, buat record inventory dengan jumlah awal nol secara aman dan tangani kemungkinan request bersamaan.

## 12.3. Stock Out

Alur:

```text
Start Database Transaction
  |
Lock Inventory Row
  |
Check Available Stock
  |
Calculate Remaining Quantity
  |
Update Inventory
  |
Insert Stock Movement
  |
Commit
```

Jika stok tidak cukup, kembalikan error:

```text
INSUFFICIENT_STOCK
```

## 12.4. POS Checkout

Checkout adalah operasi paling sensitif dalam sistem transaksi.

Alur:

```text
POST /pos/checkout
        |
        v
Validate User
        |
        v
Validate Business and Store
        |
        v
Check Idempotency Key
        |
        v
Start DB Transaction
        |
        v
Load Products and Current Prices
        |
        v
Lock Inventory Rows
        |
        v
Validate Stock
        |
        v
Calculate Subtotal and Grand Total
        |
        v
Validate Payment Records
        |
        v
Create Sale
        |
        v
Create Sale Items
        |
        v
Create Payments
        |
        v
Reduce Inventory
        |
        v
Create Stock Movements (`SALE`)
        |
        v
Commit Transaction
        |
        v
Return Receipt Data
```

### Checkout Rules

1. Semua produk harus aktif.
2. Semua produk harus berasal dari business yang sama.
3. Semua stok harus berasal dari store yang dipilih (pada MVP menggunakan toko utama).
4. Quantity harus lebih besar dari nol.
5. Harga diambil dari database, bukan dipercaya dari frontend.
6. Harga produk bersifat **tax-exclusive**. Diskon mendukung nominal tetap (Rupiah) dan persentase, dengan total diskon tidak boleh melebihi subtotal.
7. Perhitungan menggunakan aritmetika desimal akurat (dilarang `float32`/`float64`) dengan pembulatan **Half-Up** per item dan pada total pajak:
   - `Item Subtotal = ROUND_HALF_UP(quantity × selling_price) - item_discount`
   - `Subtotal = SUM(Item Subtotal)`
   - `Taxable Amount = Subtotal - transaction_discount`
   - `Tax Amount = ROUND_HALF_UP(Taxable Amount × tax_percentage_snapshot / 100)`
   - `Grand Total = Taxable Amount + Tax Amount`
8. Total pembayaran aktif harus lunas (`SUM(payment.amount) == grand_total`), termasuk untuk split payment.
9. Stok tidak boleh negatif (`quantity >= 0`). Checkout wajib ditolak dengan `INSUFFICIENT_STOCK` jika stok tidak mencukupi.
10. Transaksi, item, pembayaran, pengurangan stok, dan stock movement harus disimpan secara atomik.
11. Setiap transaksi memiliki nomor unik per business.
12. Checkout harus mendukung idempotency.

### Idempotency

Tujuan: mencegah transaksi ganda ketika kasir menekan tombol checkout berulang kali atau request dikirim ulang akibat masalah jaringan.

Frontend mengirim:

```http
Idempotency-Key: unique-request-key
```

Backend:
- Memeriksa key.
- Jika key belum digunakan, proses checkout.
- Jika key sudah selesai diproses, kembalikan hasil transaksi sebelumnya.
- Jika key sedang diproses, tangani sebagai konflik atau status processing.

Idempotency key harus unik dalam lingkup business dan endpoint yang relevan.

### Concurrency Control

Dua kasir dapat menjual produk yang sama secara bersamaan.

Gunakan row-level locking:

```sql
SELECT quantity
FROM inventories
WHERE business_id = ?
AND store_id = ?
AND product_id = ?
FOR UPDATE;
```

Setelah row terkunci:
- Periksa jumlah stok.
- Kurangi stok.
- Simpan movement.
- Commit.

Jika stok tidak cukup, rollback.

Semua item inventory harus dikunci dengan urutan yang konsisten, misalnya berdasarkan product_id, untuk mengurangi risiko deadlock.

## 12.5. Payment Validation

Contoh:

```text
Grand Total: Rp100.000

Payment:
Cash: Rp40.000
QRIS: Rp60.000

Total Paid: Rp100.000
```

Validasi:

```text
SUM(payment.amount) == grand_total
```

Untuk pembayaran cash:
- Nominal yang diterima minimal sebesar nominal cash yang harus dibayar.
- Kembalian dihitung dari nominal uang yang diterima dikurangi bagian pembayaran cash yang menjadi kewajiban transaksi.

Untuk split payment, data uang diterima dan kembalian harus dicatat secara jelas agar tidak salah menghitung pembayaran tunai.

Pembayaran non-tunai tetap hanya dicatat manual.

## 12.6. Sales Income

Pendapatan penjualan **dihitung langsung dari tabel `sales`** yang berstatus `COMPLETED` (bukan membuat record otomatis ke tabel `incomes`).
- Tabel `incomes` hanya digunakan untuk pemasukan manual (`MANUAL`).
- Transaksi yang dibatalkan (`VOIDED`) otomatis dikecualikan dari laporan penjualan dan laba rugi.

## 12.7. Void Transaction

Alur:

```text
Start DB Transaction
  |
Load Sale FOR UPDATE
  |
Check Sale Status (must be COMPLETED)
  |
Check Permission (transaction.void)
  |
Update Sale Status to VOIDED + Void Payments
  |
For each item in Sale:
  |-- if restock == true:
  |     Update sale_items.is_restocked = true
  |     Restore Inventory + Insert Stock Movement (SALE_VOID)
  |-- if restock == false:
        Update sale_items.is_restocked = false (do not change inventory)
  |
Create Audit Log (SALE_VOIDED)
  |
Commit
```

Ketentuan:
- Transaksi yang sudah VOIDED tidak boleh di-void kembali.
- Alasan pembatalan wajib diisi.
- Keputusan *restock* dilakukan **per item**: hanya item yang dipilih untuk di-restock yang menambah kembali stok di `inventories` dan membuat `stock_movements` (`SALE_VOID`).
- Item yang tidak di-restock tidak boleh menambah stok.
- Void tidak boleh menghapus riwayat transaksi dan harus tercatat di `audit_logs`.

---

# 13. Financial Calculation Design

## 13.1. Sales

Net Sales (tidak termasuk pajak, dari transaksi `COMPLETED`):

```text
Net Sales = SUM(sales.subtotal - sales.discount_amount)
```

## 13.2. COGS

```text
COGS = SUM(
    sale_items.quantity *
    sale_items.cost_price_snapshot
)
```

Hanya transaksi yang valid dan tidak dibatalkan yang masuk dalam perhitungan.

## 13.3. Gross Profit

```text
Gross Profit = Net Sales - COGS
```

## 13.4. Other Income

Pemasukan manual selain penjualan.

```text
Other Income = SUM(valid manual incomes)
```

## 13.5. Operating Expenses

```text
Operating Expenses = SUM(valid expenses)
```

Pastikan pembelian stok barang tidak dimasukkan ke biaya operasional jika HPP sudah dihitung saat barang terjual.

## 13.6. Net Profit

```text
Net Profit =
Gross Profit
+ Other Income
- Operating Expenses
```

## 13.7. Profit Margin

```text
Profit Margin =
(Net Profit / (Net Sales + Other Income)) * 100
```

Jika `(Net Sales + Other Income)` bernilai nol, hasil harus ditangani tanpa pembagian nol (kembalikan 0).

## 13.8. Important Financial Rules

- Jangan menghitung sales income dua kali.
- Jangan memasukkan voided sale.
- Jangan menghitung voided expense.
- Jangan mengubah HPP historis ketika harga modal produk berubah.
- Jangan menyamakan total penjualan dengan saldo kas.
- Jangan mengklaim saldo bank aktual tanpa rekonsiliasi.

Laporan versi awal merupakan laporan manajemen sederhana, bukan laporan akuntansi double-entry.

---

# 14. Authentication and Authorization Design

## 14.1. Authentication Flow

```text
User Login
    |
    v
Find User by Email
    |
    v
Verify Password Hash
    |
    v
Create Session
    |
    v
Set Secure Cookie
    |
    v
Return User Information
```

## 14.2. Session Rules

- Session memiliki expiration (`SESSION_TTL_HOURS`, default 24 jam).
- Logout mencabut session (`revoked_at`).
- User nonaktif tidak boleh membuat session baru.
- Session yang sudah dicabut tidak dapat digunakan.
- Password change dapat mencabut session lain sesuai kebijakan keamanan.
- User dengan `must_change_password = true` wajib mengganti password sebelum mengakses endpoint operasional bisnis.

## 14.3. Authorization Flow

```text
Request
  |
Authenticate User
  |
Resolve Business
  |
Check Membership
  |
Check Role
  |
Check Permission
  |
Allow / Deny
```

Contoh:

```text
Cashier
  |
POST /products
  |
Check product.create
  |
Permission Denied
  |
403 Forbidden
```

## 14.4. Permission Checking

Gunakan permission code.

Contoh pseudocode:

```go
func (s *ProductService) Create(
    ctx context.Context,
    input CreateProductInput,
) error {
    // Business context must already be validated.
    // Check permission before modifying data.
    // Validate category ownership.
    // Create product through repository.
    return nil
}
```

Pseudocode di atas hanya ilustrasi struktur. Implementasi aktual harus menggunakan interface authorization dan error handling proyek.

---

# 15. File Upload Architecture

## 15.1. Storage Strategy

Gunakan object storage untuk gambar produk dan lampiran.

Contoh:
- Cloudflare R2.
- AWS S3.
- S3-compatible storage.

Jangan menyimpan file gambar berukuran besar sebagai BLOB di tabel products.

## 15.2. Upload Flow

```text
Frontend
   |
Select Image
   |
Backend Validation
   |
Storage Upload
   |
Get File URL
   |
Save URL to Database
```

## 15.3. Validation

- JPG.
- JPEG.
- PNG.
- WebP.
- Maksimal 2 MB untuk gambar produk pada konfigurasi awal.
- Periksa MIME type dan file signature.
- Buat nama file unik.
- Jangan menggunakan nama file pengguna sebagai path penyimpanan langsung.

## 15.4. Deletion

Jika gambar produk diganti:
- Perbarui URL di database.
- Hapus file lama setelah perubahan database berhasil.
- Gunakan mekanisme cleanup jika penghapusan file gagal.

---

# 16. Frontend Application Design

## 16.1. Main Layout

```text
+------------------------------------------------+
| Sidebar       | Topbar                          |
|               +--------------------------------|
| Dashboard     |                                |
| POS           |          Main Content          |
| Transactions  |                                |
| Products      |                                |
| Inventory     |                                |
| Finance       |                                |
| Reports       |                                |
| Settings      |                                |
|               |                                |
+------------------------------------------------+
```

## 16.2. Main Routes

```text
/login
/register

/app
/app/dashboard

/app/pos
/app/transactions
/app/transactions/:id

/app/products
/app/products/create
/app/products/:id

/app/categories

/app/inventory
/app/inventory/movements
/app/inventory/adjustments

/app/finance
/app/finance/incomes
/app/finance/expenses
/app/finance/reports

/app/customers
/app/suppliers
/app/purchases
/app/employees

/app/settings/business
/app/settings/stores
/app/settings/members
/app/settings/roles
```

## 16.3. Route Protection

Frontend:
- Tidak login → arahkan ke login.
- Login tanpa business → arahkan ke pembuatan business.
- Login dengan business → tampilkan aplikasi.
- Tidak memiliki permission → tampilkan halaman akses ditolak.

Backend tetap melakukan semua pemeriksaan otorisasi.

## 16.4. API Client

Buat satu API client terpusat.

Tanggung jawab:
- Base URL.
- Credential/cookie configuration.
- JSON serialization.
- Error handling.
- Response parsing.
- Request timeout.
- Penanganan 401.
- Pengiriman business context.

Jangan membuat konfigurasi API berbeda-beda di setiap komponen.

## 16.5. POS State

Gunakan Zustand untuk keranjang POS.

Contoh struktur:

```typescript
type CartItem = {
  productId: string;
  name: string;
  quantity: number;
  sellingPrice: number;
};

type POSState = {
  items: CartItem[];
  addItem: (item: CartItem) => void;
  updateQuantity: (
    productId: string,
    quantity: number
  ) => void;
  removeItem: (productId: string) => void;
  clearCart: () => void;
};
```

Harga dalam frontend hanya digunakan untuk tampilan sementara.

Backend tetap mengambil harga dan menghitung total final dari database.

---

# 17. Security Architecture

## 17.1. Password

Gunakan Argon2id atau bcrypt dengan konfigurasi yang sesuai.

Jangan:
- Menyimpan password biasa.
- Mengirim password kembali melalui response.
- Menulis password ke log.
- Menggunakan hash cepat seperti SHA-256 sebagai password hashing mandiri.

## 17.2. SQL Injection

Gunakan parameterized query.

Contoh:

```sql
SELECT *
FROM products
WHERE business_id = ?
AND id = ?;
```

Jangan menggabungkan input pengguna langsung ke SQL string.

## 17.3. CSRF

Jika menggunakan cookie authentication:
- Aktifkan perlindungan CSRF.
- Gunakan SameSite cookie yang sesuai.
- Validasi Origin/Referer untuk request mutasi bila sesuai.
- Konfigurasikan CORS secara spesifik.

## 17.4. XSS

- Hindari merender HTML tidak tepercaya.
- Escape output.
- Validasi input.
- Gunakan Content Security Policy jika memungkinkan.

## 17.5. Rate Limiting

Terapkan rate limiting pada:
- Login.
- Register.
- Password change.
- Endpoint sensitif.

## 17.6. Tenant Security

Setiap operasi harus memvalidasi:
- User.
- Membership.
- Business.
- Store.
- Resource ownership.

## 17.7. Audit

Catat:
- Void transaction.
- Stock adjustment.
- Role changes.
- Expense modifications.
- Business setting changes.
- Platform administrator actions.

---

# 18. Error Handling and Logging

## 18.1. Error Handling

Gunakan application error yang konsisten.

Contoh kategori:
- Validation error.
- Not found.
- Forbidden.
- Conflict.
- Business rule violation.
- Internal error.

Service mengembalikan application error, lalu handler menerjemahkannya menjadi HTTP status dan response.

Jangan menampilkan error database mentah kepada frontend.

## 18.2. Logging

Gunakan structured logging.

Contoh informasi:
- Timestamp.
- Level.
- Request ID.
- User ID jika tersedia.
- Business ID jika tersedia.
- HTTP method.
- Endpoint.
- Status code.
- Processing duration.

Jangan mencatat:
- Password.
- Session token.
- Cookie.
- Secret key.
- Informasi pembayaran sensitif yang tidak diperlukan.

---

# 19. Testing Strategy

## 19.1. Unit Testing

Fokus:
- Product validation.
- Discount calculation.
- Tax calculation.
- Payment validation.
- Profit calculation.
- Permission checking.
- Stock validation.

## 19.2. Integration Testing

Fokus:
- Repository.
- Database transaction.
- Foreign key.
- Stock movement.
- Checkout.
- Void transaction.
- Tenant isolation.

Gunakan database test terpisah, bukan database development.

## 19.3. End-to-End Testing

Contoh alur:

```text
Register
  |
Create Business
  |
Create Product
  |
Stock In
  |
Login as Cashier
  |
Create Sale
  |
Record Payment
  |
Verify Stock
  |
Verify Transaction
  |
Verify Financial Report
```

## 19.4. Critical Test Cases

1. User A tidak dapat mengakses produk Business B.
2. Cashier tidak dapat mengubah produk.
3. Stok tidak boleh negatif.
4. Checkout gagal tidak boleh membuat transaksi parsial.
5. Checkout request duplikat tidak membuat transaksi ganda.
6. Harga transaksi historis tidak berubah.
7. HPP historis tidak berubah.
8. Void transaction mengembalikan stok sesuai kondisi barang.
9. Void transaction membalik pencatatan keuangan.
10. Dua kasir tidak dapat menjual stok terakhir secara bersamaan.

---

# 20. Environment Configuration

Gunakan `.env` untuk konfigurasi lokal.

Contoh `.env.example`:

```env
APP_ENV=development
APP_PORT=8080
APP_NAME=business-management-saas

DATABASE_HOST=localhost
DATABASE_PORT=3306
DATABASE_USER=root
DATABASE_PASSWORD=
DATABASE_NAME=business_management

SESSION_SECRET=
SESSION_TTL_HOURS=24

REDIS_HOST=localhost
REDIS_PORT=6379

STORAGE_ENDPOINT=
STORAGE_BUCKET=
STORAGE_ACCESS_KEY=
STORAGE_SECRET_KEY=

FRONTEND_URL=http://localhost:5173
```

Ketentuan:
- Jangan commit file `.env`.
- Commit `.env.example`.
- Gunakan secret yang berbeda pada setiap environment.
- Production secret tidak boleh berada di source code.

---

# 21. Local Development Setup

## 21.1. Docker Compose Services

Untuk development:

```text
docker-compose
  |
  +-- backend
  |
  +-- frontend
  |
  +-- mysql
  |
  +-- redis (optional)
```

Object storage dapat menggunakan layanan lokal S3-compatible jika dibutuhkan.

## 21.2. Development Commands

Contoh:

```bash
# Backend
cd backend
go mod tidy
go run ./cmd/api

# Frontend
cd frontend
npm install
npm run dev

# Database
docker compose up -d mysql

# Migration
make migrate-up
```

Command migration harus disesuaikan dengan konfigurasi proyek.

## 21.3. Required Local Services

Minimal:
- Go runtime.
- Node.js.
- MySQL.
- Git.
- Docker.

Redis baru diperlukan ketika modul yang menggunakannya mulai dikembangkan.

---

# 22. Deployment Architecture

## 22.1. Initial Deployment

```text
             Internet
                 |
                 v
              Nginx
                 |
        +--------+--------+
        |                 |
        v                 v
     Frontend          Backend
                          |
                          v
                        MySQL
                          |
                          v
                   Object Storage
```

Redis dapat ditambahkan sesuai kebutuhan.

## 22.2. Deployment Requirements

- HTTPS wajib digunakan.
- Database tidak boleh dibuka langsung ke internet.
- Gunakan environment variables.
- Migration harus dijalankan secara terkontrol.
- Backup database harus tersedia.
- Gunakan health check.
- Log harus dapat diperiksa.
- Jangan menyimpan file upload di container yang bersifat sementara.

---

# 23. Performance Guidelines

## 23.1. Database

- Gunakan index untuk business_id.
- Gunakan index untuk store_id.
- Gunakan index untuk created_at dan kolom filter yang sering digunakan.
- Hindari N+1 query.
- Gunakan pagination.
- Hindari mengambil seluruh data transaksi sekaligus.

## 23.2. API

- Batasi ukuran request.
- Gunakan timeout.
- Gunakan pagination.
- Hindari response dengan data yang tidak diperlukan.
- Gunakan query khusus untuk dashboard.

## 23.3. Frontend

- Gunakan lazy loading untuk halaman.
- Gunakan pagination untuk tabel besar.
- Hindari re-render yang tidak perlu.
- Optimalkan ukuran gambar.
- Gunakan skeleton untuk loading.

## 23.4. Caching

Caching hanya diterapkan jika memang dibutuhkan.

Data yang berpotensi di-cache:
- Product categories.
- Business settings.
- Permission definitions.
- Dashboard summary.

Jangan menggunakan cache sebagai sumber kebenaran stok atau transaksi.

---

# 24. Development Phases

Implementasi teknis harus mengikuti urutan berikut.

## Phase 1 — Project Foundation

Backend:
- Setup Go project.
- Setup router.
- Setup MySQL.
- Setup migration.
- Setup logger.
- Setup response handler.
- Setup error handling.
- Setup configuration.

Frontend:
- Setup React.
- Setup TypeScript.
- Setup Tailwind.
- Setup shadcn/ui.
- Setup router.
- Setup API client.
- Setup layout.

Output:
Aplikasi dapat dijalankan secara lokal.

## Phase 2 — Authentication and Tenant

Backend:
- User repository.
- Register.
- Login.
- Logout.
- Session management.
- Business.
- Membership.
- Tenant context.
- Basic RBAC.

Frontend:
- Register page.
- Login page.
- Business setup page.
- Business switcher.
- Protected route.

Output:
Pengguna dapat membuat akun dan bisnis.

## Phase 3 — Product Management

Backend:
- Product CRUD.
- Category CRUD.
- Search.
- Filter.
- Pagination.
- Image upload.

Frontend:
- Product list.
- Product form.
- Product detail.
- Category management.

Output:
Pengguna dapat mengelola produk.

## Phase 4 — Inventory

Backend:
- Inventory repository.
- Stock in.
- Stock out.
- Stock adjustment.
- Stock movement.
- Low stock.

Frontend:
- Inventory list.
- Stock form.
- Adjustment form.
- Movement history.

Output:
Stok dapat dikelola dan ditelusuri.

## Phase 5 — POS and Transaction

Backend:
- POS product lookup.
- Checkout.
- Payment recording.
- Idempotency.
- Transaction history.
- Void transaction.
- Receipt data.

Frontend:
- POS page.
- Cart.
- Checkout modal.
- Payment form.
- Transaction list.
- Transaction detail.

Output:
Aplikasi dapat digunakan untuk penjualan.

## Phase 6 — Finance

Backend:
- Income.
- Expense.
- HPP calculation.
- Profit calculation.
- Financial overview.

Frontend:
- Finance dashboard.
- Income list.
- Expense list.
- Financial report.

Output:
Pemilik bisnis dapat memantau keuangan.

## Phase 7 — Dashboard and Reports

Backend:
- Summary queries.
- Sales reports.
- Product reports.
- Inventory reports.
- Financial reports.

Frontend:
- Dashboard cards.
- Charts.
- Filters.
- Export.

Output:
Pemilik bisnis dapat menganalisis performa bisnis.

## Phase 8 — Additional Business Modules

- Customer.
- Supplier.
- Purchase.
- Employee.
- Audit.
- Notifications.
- Multi-store enhancements.

Output:
Operasional bisnis menjadi lebih lengkap.

## Phase 9 — Platform Administration

- Super Admin authentication.
- Business listing.
- Business status management.
- Platform statistics.
- Platform audit.

Output:
Platform dapat dikelola oleh administrator.

---

# 25. Definition of Done

Setiap modul dianggap selesai jika:

1. Backend endpoint berfungsi.
2. Business logic sesuai PRD.
3. Validasi request tersedia.
4. Permission diperiksa.
5. Tenant isolation diuji.
6. Database migration tersedia.
7. Error handling konsisten.
8. Unit test tersedia untuk business logic penting.
9. Integration test tersedia untuk operasi kritis.
10. Frontend terhubung dengan API.
11. Loading state tersedia.
12. Error state tersedia.
13. Empty state tersedia.
14. Dokumentasi API diperbarui.
15. Tidak ada mock data yang digunakan sebagai data produksi.

---

# 26. Rules for Junior Developers and AI Coding Assistants

Bagian ini merupakan aturan wajib ketika mengembangkan aplikasi.

## 26.1. Sebelum Membuat Kode

Developer harus:
1. Membaca PRD.
2. Membaca TDD.
3. Memahami phase saat ini.
4. Memeriksa struktur folder.
5. Memeriksa modul yang sudah ada.
6. Memahami database schema yang berlaku.
7. Memahami API contract yang berlaku.

Jangan membuat struktur baru tanpa memeriksa struktur proyek.

## 26.2. Ketika Mengimplementasikan Fitur

Setiap task harus:
- Memiliki satu tujuan.
- Memiliki scope yang jelas.
- Memiliki acceptance criteria.
- Menyebutkan modul yang terpengaruh.
- Menentukan kebutuhan database.
- Menentukan kebutuhan API.
- Menentukan test yang diperlukan.

## 26.3. AI Coding Rules

AI coding assistant harus mengikuti aturan:

1. Jangan membuat seluruh aplikasi dalam satu prompt.
2. Jangan mengubah arsitektur tanpa persetujuan.
3. Jangan membuat tabel baru tanpa memeriksa schema.
4. Jangan mengarang API contract.
5. Jangan membuat mock implementation sebagai implementasi final.
6. Jangan menghapus kode yang sudah ada tanpa alasan.
7. Jangan mengubah modul yang tidak terkait.
8. Jangan mengabaikan error handling.
9. Jangan melewati validasi tenant.
10. Jangan menempatkan business logic di frontend.
11. Jangan menggunakan float untuk nominal uang.
12. Jangan mengubah stok tanpa stock movement.
13. Jangan menganggap pembayaran manual sudah diverifikasi.
14. Jangan menambahkan payment gateway.
15. Jangan menambahkan subscription billing pada scope versi awal.

Jika terdapat requirement yang belum jelas, AI harus menyampaikan asumsi atau bertanya terlebih dahulu.

## 26.4. Task Completion Report

Setelah menyelesaikan task, AI harus menjelaskan:

```text
TASK COMPLETION REPORT

1. Feature:
   Nama fitur.

2. Files Created:
   Daftar file baru.

3. Files Modified:
   Daftar file yang diubah.

4. Database Changes:
   Migration atau perubahan schema.

5. API Changes:
   Endpoint yang ditambahkan atau diubah.

6. Business Logic:
   Penjelasan aturan yang diimplementasikan.

7. Tests:
   Test yang dijalankan dan hasilnya.

8. Known Limitations:
   Keterbatasan yang masih ada.

9. Next Recommended Task:
   Task berikutnya.
```

---

# 27. Technical Decisions Summary

| Area | Decision |
|---|---|
| Architecture | Modular Monolith |
| Backend | Golang |
| Router | Chi |
| Frontend | React + TypeScript |
| Build Tool | Vite |
| Database | MySQL 8.x |
| Query Layer | database/sql + sqlc |
| Migration | golang-migrate |
| Authentication | Secure server-side session |
| Authorization | RBAC |
| API | REST API |
| API Versioning | /api/v1 |
| Documentation | OpenAPI 3.x |
| Frontend State | TanStack Query + Zustand |
| UI | Tailwind + shadcn/ui |
| Chart | Recharts |
| Cache | Redis optional |
| File Storage | S3-compatible |
| Deployment | Docker |
| Payment Gateway | Not included |
| Subscription Billing | Not included |

---

# 28. Final Technical Direction

Aplikasi Business Management SaaS harus dikembangkan menggunakan Modular Monolith dengan Golang sebagai backend, React + TypeScript sebagai frontend, dan MySQL sebagai database utama.

Fokus utama implementasi adalah:

1. Fondasi authentication dan multi-tenancy.
2. Product management.
3. Inventory management.
4. POS dan transaction processing.
5. Manual payment recording.
6. Financial management.
7. Dashboard dan reporting.

Sistem harus memastikan bahwa transaksi, stok, pembayaran, dan pencatatan keuangan memiliki konsistensi data.

Payment Gateway, SaaS Subscription Billing, dan fitur kompleks lainnya tidak termasuk dalam implementasi versi awal.

**Prinsip akhir: implementasikan setiap modul secara bertahap, uji sebelum melanjutkan, dan jadikan PRD, TDD, Database Schema, serta API Contract sebagai sumber acuan utama selama pengembangan.**