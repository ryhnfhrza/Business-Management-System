# DATABASE DESIGN & ENTITY RELATIONSHIP DIAGRAM (ERD)
# Business Management SaaS
### POS, Inventory, and Financial Management Platform

**Document Version:** 1.0  
**Status:** Database Design Specification  
**Database Engine:** MySQL 8.x  
**Storage Engine:** InnoDB  
**Character Set:** utf8mb4  
**Backend:** Golang  
**Architecture:** Modular Monolith  
**Based On:** PRD v1.0 and TDD v1.0

---

# 1. Document Overview

## 1.1. Purpose

Dokumen ini menjelaskan rancangan database untuk aplikasi Business Management SaaS.

Database digunakan untuk menyimpan:

1. Data pengguna dan autentikasi.
2. Data tenant dan business.
3. Data membership dan permission.
4. Data toko atau cabang.
5. Data produk dan kategori.
6. Data inventori dan pergerakan stok.
7. Data transaksi penjualan.
8. Data pembayaran manual.
9. Data pemasukan dan pengeluaran.
10. Data pelanggan.
11. Data supplier dan pembelian.
12. Data audit log.
13. Data notifikasi.

Database harus mendukung konsistensi transaksi, isolasi data antarbisnis, dan pengembangan fitur secara bertahap.

## 1.2. Database Design Principles

Semua developer wajib mengikuti aturan berikut:

1. Gunakan MySQL 8.x dengan InnoDB.
2. Gunakan UUID sebagai primary key.
3. Gunakan foreign key untuk menjaga integritas relasi.
4. Gunakan `business_id` untuk membatasi data bisnis.
5. Gunakan `BIGINT` untuk nominal uang dalam Rupiah.
6. Gunakan `DECIMAL(18,3)` untuk quantity.
7. Jangan gunakan `FLOAT` atau `DOUBLE` untuk uang.
8. Simpan harga dan modal produk pada detail transaksi sebagai snapshot.
9. Setiap perubahan stok harus dicatat dalam `stock_movements`.
10. Jangan menghapus transaksi yang sudah selesai secara permanen.
11. Gunakan database transaction untuk operasi yang mengubah beberapa tabel sekaligus.
12. Semua perubahan schema harus melalui migration.

## 1.3. Scope Database

Database dibagi menjadi dua kelompok:

**Core MVP:**
- Authentication.
- Tenant dan business.
- Membership dan RBAC.
- Store.
- Product.
- Inventory.
- POS.
- Transaction.
- Manual payment.
- Income dan expense.
- Audit log.

**Future Development:**
- Customer.
- Supplier.
- Purchase.
- Employee.
- Attendance.
- Advanced notification.
- Subscription.
- Payment gateway.

Subscription dan payment gateway tidak termasuk database versi awal.

---

# 2. Global Database Standards

## 2.1. Naming Convention

Gunakan format snake_case.

| Object | Convention | Example |
|---|---|---|
| Table | Plural | products |
| Column | snake_case | selling_price |
| Primary Key | id | id |
| Foreign Key | entity_id | business_id |
| Timestamp | created_at | created_at |
| Boolean | is_ prefix | is_active |
| Index | idx_ | idx_products_business |
| Unique | uq_ | uq_products_sku |

Hindari nama tabel atau kolom yang merupakan reserved keyword MySQL.

## 2.2. Primary Key

Gunakan UUID dalam format `CHAR(36)`.

Contoh:

```text
550e8400-e29b-41d4-a716-446655440000
```

Keuntungan:
- ID tidak mudah ditebak secara berurutan.
- Cocok untuk identifier API.
- Mempermudah penggabungan data dari beberapa sumber di masa depan.

Untuk implementasi awal, UUID string lebih mudah dibaca dan dipahami junior developer.

Semua UUID harus dibuat menggunakan generator UUID yang sesuai. Jangan membuat UUID sendiri dengan menggabungkan timestamp dan angka acak sederhana.

## 2.3. Monetary Data

Gunakan:

```sql
BIGINT
```

Satuan uang disimpan sebagai Rupiah penuh.

Contoh:

| Tampilan | Nilai database |
|---|---:|
| Rp5.000 | 5000 |
| Rp10.500 | 10500 |
| Rp1.000.000 | 1000000 |

Jangan menggunakan:

```sql
FLOAT
DOUBLE
```

untuk harga produk, pembayaran, diskon, pajak, atau pengeluaran.

## 2.4. Quantity

Gunakan:

```sql
DECIMAL(18,3)
```

Contoh:

| Quantity | Nilai |
|---|---:|
| 1 pcs | 1.000 |
| 2.5 kg | 2.500 |
| 0.25 liter | 0.250 |

Gunakan tipe data yang sama untuk quantity inventori, quantity penjualan, dan quantity pergerakan stok.

## 2.5. Timestamp

Gunakan:

```sql
DATETIME(3)
```

Kolom standar:

```text
created_at
updated_at
```

Simpan waktu dalam UTC.

Timezone bisnis disimpan pada tabel `businesses` dan digunakan saat menampilkan waktu kepada pengguna.

## 2.6. Soft Delete

Untuk data master yang masih memiliki kemungkinan digunakan dalam transaksi historis, utamakan status `ACTIVE` dan `INACTIVE`.

Contoh:
- Products.
- Categories.
- Stores.
- Customers.
- Suppliers.

Untuk transaksi:
- Gunakan `VOIDED`, bukan DELETE.
- Jangan menghapus transaksi yang telah selesai.
- Simpan alasan dan pengguna yang melakukan pembatalan.

Soft delete dengan `deleted_at` dapat digunakan jika memang dibutuhkan, tetapi tidak perlu diterapkan pada semua tabel.

---

# 3. Database Architecture

## 3.1. Tenant Structure

Struktur tenant:

```text
TENANT
  |
  | 1:1
  |
BUSINESS
  |
  +---- STORE
  |
  +---- PRODUCT
  |
  +---- CATEGORY
  |
  +---- INVENTORY
  |
  +---- SALES
  |
  +---- FINANCE
```

Untuk versi 1.0:

- Satu tenant memiliki satu business.
- Satu business dapat memiliki banyak store.
- Satu user dapat menjadi anggota beberapa business.
- Setiap data operasional harus memiliki `business_id`.

## 3.2. Data Isolation

Contoh:

```text
Tenant A
  Business A
    Store A1
    Store A2
    Product A
    Sales A

Tenant B
  Business B
    Store B1
    Product B
    Sales B
```

Business A tidak boleh mengakses data Business B.

Setiap query harus menggunakan `business_id` dari konteks request yang sudah divalidasi oleh backend.

Jangan mempercayai `business_id` yang dikirim pengguna tanpa memeriksa membership.

---

# 4. Entity Relationship Diagram (ERD)

Diagram berikut menggambarkan hubungan tabel inti versi 1.0.

## 4.1. Core ERD

```mermaid
erDiagram
    USERS ||--o{ MEMBERSHIPS : has
    TENANTS ||--|| BUSINESSES : owns
    BUSINESSES ||--o{ MEMBERSHIPS : contains
    BUSINESSES ||--o{ STORES : has

    BUSINESSES ||--o{ ROLES : defines
    ROLES ||--o{ ROLE_PERMISSIONS : contains
    PERMISSIONS ||--o{ ROLE_PERMISSIONS : assigned
    MEMBERSHIPS ||--o{ MEMBERSHIP_ROLES : assigned
    ROLES ||--o{ MEMBERSHIP_ROLES : assigned

    BUSINESSES ||--o{ PRODUCT_CATEGORIES : defines
    BUSINESSES ||--o{ PRODUCTS : owns
    PRODUCT_CATEGORIES o|--o{ PRODUCTS : categorizes

    STORES ||--o{ INVENTORIES : holds
    PRODUCTS ||--o{ INVENTORIES : tracked
    INVENTORIES ||--o{ STOCK_MOVEMENTS : records
    PRODUCTS ||--o{ STOCK_MOVEMENTS : moves
    STORES ||--o{ STOCK_MOVEMENTS : records

    BUSINESSES ||--o{ SALES : owns
    STORES ||--o{ SALES : receives
    USERS ||--o{ SALES : operates
    SALES ||--|{ SALE_ITEMS : contains
    PRODUCTS ||--o{ SALE_ITEMS : references

    SALES ||--o{ PAYMENTS : paid_by
    PAYMENT_METHODS ||--o{ PAYMENTS : uses

    BUSINESSES ||--o{ INCOME_CATEGORIES : defines
    BUSINESSES ||--o{ INCOMES : records
    INCOME_CATEGORIES o|--o{ INCOMES : categorizes

    BUSINESSES ||--o{ EXPENSE_CATEGORIES : defines
    BUSINESSES ||--o{ EXPENSES : records
    EXPENSE_CATEGORIES o|--o{ EXPENSES : categorizes

    BUSINESSES ||--o{ CUSTOMERS : has
    CUSTOMERS o|--o{ SALES : purchases

    USERS ||--o{ AUDIT_LOGS : performs
    BUSINESSES ||--o{ AUDIT_LOGS : tracks
```

Catatan:
- Relasi yang menggunakan `o|` menunjukkan foreign key opsional.
- Diagram tidak menampilkan seluruh kolom dan constraint.
- Tabel pembelian dan supplier dijelaskan pada bagian pengembangan lanjutan.

## 4.2. Product and Inventory ERD

```mermaid
erDiagram
    BUSINESSES ||--o{ PRODUCT_CATEGORIES : has
    BUSINESSES ||--o{ PRODUCTS : owns
    PRODUCT_CATEGORIES o|--o{ PRODUCTS : groups

    PRODUCTS ||--o{ INVENTORIES : tracked
    STORES ||--o{ INVENTORIES : stores

    PRODUCTS ||--o{ STOCK_MOVEMENTS : records
    STORES ||--o{ STOCK_MOVEMENTS : records

    INVENTORIES {
        char id PK
        char business_id FK
        char store_id FK
        char product_id FK
        decimal quantity
        datetime updated_at
    }

    STOCK_MOVEMENTS {
        char id PK
        char business_id FK
        char store_id FK
        char product_id FK
        varchar movement_type
        decimal quantity
        decimal quantity_before
        decimal quantity_after
        varchar reference_type
        char reference_id
        char created_by FK
        datetime created_at
    }
```

## 4.3. POS and Transaction ERD

```mermaid
erDiagram
    BUSINESSES ||--o{ SALES : owns
    STORES ||--o{ SALES : receives
    USERS ||--o{ SALES : handles
    CUSTOMERS o|--o{ SALES : belongs_to

    SALES ||--|{ SALE_ITEMS : contains
    PRODUCTS ||--o{ SALE_ITEMS : references

    SALES ||--o{ PAYMENTS : receives
    PAYMENT_METHODS ||--o{ PAYMENTS : uses

    SALES {
        char id PK
        char business_id FK
        char store_id FK
        char cashier_id FK
        char customer_id FK
        varchar transaction_number
        bigint subtotal
        bigint discount_amount
        decimal tax_percentage_snapshot
        bigint tax_amount
        bigint grand_total
        varchar status
        datetime created_at
    }

    SALE_ITEMS {
        char id PK
        char sale_id FK
        char product_id FK
        varchar product_name_snapshot
        varchar sku_snapshot
        decimal quantity
        bigint selling_price_snapshot
        bigint cost_price_snapshot
        bigint discount_amount
        bigint subtotal
        boolean is_restocked
    }

    PAYMENTS {
        char id PK
        char business_id FK
        char sale_id FK
        char payment_method_id FK
        bigint amount
        bigint cash_received
        bigint change_amount
        varchar reference_number
        varchar status
    }
```

## 4.4. Finance ERD

```mermaid
erDiagram
    BUSINESSES ||--o{ INCOME_CATEGORIES : has
    BUSINESSES ||--o{ INCOMES : records
    INCOME_CATEGORIES o|--o{ INCOMES : categorizes

    BUSINESSES ||--o{ EXPENSE_CATEGORIES : has
    BUSINESSES ||--o{ EXPENSES : records
    EXPENSE_CATEGORIES o|--o{ EXPENSES : categorizes

    INCOMES {
        char id PK
        char business_id FK
        char store_id FK
        char category_id FK
        varchar income_number
        bigint amount
        varchar source_type
        date income_date
        varchar status
    }

    EXPENSES {
        char id PK
        char business_id FK
        char store_id FK
        char category_id FK
        varchar expense_number
        bigint amount
        varchar description
        date expense_date
        varchar payment_method
        varchar status
    }
```

---

# 5. Table Specification

Bagian ini menjelaskan struktur tabel yang digunakan.

# 5.1. Authentication Module

## Table: users

Menyimpan data akun pengguna.

| Column | Type | Constraint | Description |
|---|---|---|---|
| id | CHAR(36) | PK | User ID |
| name | VARCHAR(150) | NOT NULL | Nama pengguna |
| email | VARCHAR(255) | UNIQUE, NOT NULL | Email |
| password_hash | VARCHAR(255) | NOT NULL | Password hash |
| avatar_url | VARCHAR(500) | NULL | Foto profil |
| status | VARCHAR(20) | NOT NULL | ACTIVE / INACTIVE |
| must_change_password | BOOLEAN | NOT NULL | Wajib ganti password saat login pertama |
| email_verified_at | DATETIME(3) | NULL | Waktu verifikasi |
| created_at | DATETIME(3) | NOT NULL | Waktu dibuat |
| updated_at | DATETIME(3) | NOT NULL | Waktu diubah |

Rules:
- Email harus unik.
- Email disimpan dalam format normalisasi yang konsisten.
- Password wajib di-hash menggunakan Argon2id.
- Password tidak boleh dikembalikan melalui API.
- User inactive tidak dapat login.
- Jika `must_change_password = TRUE`, user wajib mengganti password saat login pertama (misalnya akun Cashier yang dibuat oleh Owner).

## Table: sessions

Menyimpan sesi autentikasi.

| Column | Type | Constraint | Description |
|---|---|---|---|
| id | CHAR(36) | PK | Session ID |
| user_id | CHAR(36) | FK users.id | Pemilik sesi |
| token_hash | VARCHAR(255) | UNIQUE, NOT NULL | Hash session token |
| expires_at | DATETIME(3) | NOT NULL | Masa berlaku |
| revoked_at | DATETIME(3) | NULL | Waktu pencabutan |
| created_at | DATETIME(3) | NOT NULL | Waktu dibuat |

Rules:
- Session harus dimiliki oleh user yang valid.
- Session expired tidak dapat digunakan.
- Logout mengisi `revoked_at`.
- Token mentah tidak disimpan di database.

---

# 5.2. Tenant and Business Module

## Table: tenants

Menyimpan batas isolasi SaaS.

| Column | Type | Constraint | Description |
|---|---|---|---|
| id | CHAR(36) | PK | Tenant ID |
| name | VARCHAR(150) | NOT NULL | Nama tenant |
| status | VARCHAR(20) | NOT NULL | ACTIVE / SUSPENDED |
| created_at | DATETIME(3) | NOT NULL | Waktu dibuat |
| updated_at | DATETIME(3) | NOT NULL | Waktu diubah |

## Table: businesses

Menyimpan profil bisnis.

| Column | Type | Constraint | Description |
|---|---|---|---|
| id | CHAR(36) | PK | Business ID |
| tenant_id | CHAR(36) | FK, UNIQUE | Tenant pemilik |
| name | VARCHAR(150) | NOT NULL | Nama bisnis |
| category | VARCHAR(100) | NULL | Kategori bisnis |
| description | TEXT | NULL | Deskripsi |
| phone | VARCHAR(30) | NULL | Nomor telepon |
| email | VARCHAR(255) | NULL | Email bisnis |
| address | TEXT | NULL | Alamat |
| logo_url | VARCHAR(500) | NULL | Logo |
| currency | CHAR(3) | NOT NULL | IDR |
| timezone | VARCHAR(64) | NOT NULL | Asia/Jakarta |
| tax_percentage | DECIMAL(5,2) | NOT NULL | Pajak default |
| status | VARCHAR(20) | NOT NULL | ACTIVE / INACTIVE |
| created_at | DATETIME(3) | NOT NULL | Waktu dibuat |
| updated_at | DATETIME(3) | NOT NULL | Waktu diubah |

Rules:
- Satu tenant hanya memiliki satu business pada versi 1.0.
- Currency default adalah IDR.
- Timezone default adalah Asia/Jakarta.
- Pajak default 0%.
- Nilai pajak tidak boleh negatif.
- Tax configuration harus divalidasi backend.

## Table: memberships

Menghubungkan user dengan business.

| Column | Type | Constraint | Description |
|---|---|---|---|
| id | CHAR(36) | PK | Membership ID |
| business_id | CHAR(36) | FK | Business |
| user_id | CHAR(36) | FK | User |
| status | VARCHAR(20) | NOT NULL | ACTIVE / INACTIVE |
| created_at | DATETIME(3) | NOT NULL | Waktu dibuat |
| updated_at | DATETIME(3) | NOT NULL | Waktu diubah |

Constraint:

```sql
UNIQUE (business_id, user_id)
```

Rules:
- User tidak boleh memiliki membership duplikat pada business yang sama.
- Membership inactive tidak dapat mengakses business.
- User dapat memiliki beberapa membership.

---

# 5.3. Authorization Module

## Table: roles

| Column | Type | Constraint | Description |
|---|---|---|---|
| id | CHAR(36) | PK | Role ID |
| business_id | CHAR(36) | FK | Business |
| name | VARCHAR(100) | NOT NULL | Nama role |
| description | VARCHAR(255) | NULL | Deskripsi |
| is_system | BOOLEAN | NOT NULL | Role bawaan |
| created_at | DATETIME(3) | NOT NULL | Waktu dibuat |

Constraint:

```sql
UNIQUE (business_id, name)
```

Role bawaan MVP:
- `OWNER`
- `CASHIER`

*(Role tambahan seperti `ADMIN`, `MANAGER`, `INVENTORY_STAFF`, dan `FINANCE_STAFF` ditunda ke pasca-MVP).*

## Table: permissions

Permission merupakan daftar hak akses yang didefinisikan oleh sistem.

| Column | Type | Constraint | Description |
|---|---|---|---|
| id | CHAR(36) | PK | Permission ID |
| code | VARCHAR(100) | UNIQUE | Permission code |
| description | VARCHAR(255) | NULL | Deskripsi |

Daftar permission MVP:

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

## Table: role_permissions

| Column | Type | Constraint | Description |
|---|---|---|---|
| role_id | CHAR(36) | PK, FK | Role |
| permission_id | CHAR(36) | PK, FK | Permission |

Primary key gabungan:

```sql
PRIMARY KEY (role_id, permission_id)
```

## Table: membership_roles

Menghubungkan membership dengan role.

| Column | Type | Constraint | Description |
|---|---|---|---|
| membership_id | CHAR(36) | PK, FK | Membership |
| role_id | CHAR(36) | PK, FK | Role |

Satu membership dapat memiliki lebih dari satu role jika dibutuhkan.

Rules:
- Role harus berasal dari business yang sama.
- Permission tidak boleh diberikan langsung dari frontend.
- Owner memiliki hak akses penuh sesuai aturan sistem.

---

# 5.4. Store Module

## Table: stores

| Column | Type | Constraint | Description |
|---|---|---|---|
| id | CHAR(36) | PK | Store ID |
| business_id | CHAR(36) | FK | Business |
| name | VARCHAR(150) | NOT NULL | Nama toko |
| code | VARCHAR(50) | NOT NULL | Kode toko |
| address | TEXT | NULL | Alamat |
| phone | VARCHAR(30) | NULL | Nomor telepon |
| timezone | VARCHAR(64) | NOT NULL | Timezone toko |
| is_primary | BOOLEAN | NOT NULL | Penanda toko utama |
| status | VARCHAR(20) | NOT NULL | ACTIVE / INACTIVE |
| created_at | DATETIME(3) | NOT NULL | Waktu dibuat |
| updated_at | DATETIME(3) | NOT NULL | Waktu diubah |

Constraint:

```sql
UNIQUE (business_id, code)
```

Rules:
- Setiap store harus memiliki business.
- Store inactive tidak dapat digunakan untuk checkout.
- Semua stok harus terhubung dengan store.

---

# 5.5. Product Module

## Table: product_categories

| Column | Type | Constraint | Description |
|---|---|---|---|
| id | CHAR(36) | PK | Category ID |
| business_id | CHAR(36) | FK | Business |
| name | VARCHAR(100) | NOT NULL | Nama kategori |
| description | TEXT | NULL | Deskripsi |
| status | VARCHAR(20) | NOT NULL | ACTIVE / INACTIVE |
| created_at | DATETIME(3) | NOT NULL | Waktu dibuat |
| updated_at | DATETIME(3) | NOT NULL | Waktu diubah |

Constraint:

```sql
UNIQUE (business_id, name)
```

## Table: products

| Column | Type | Constraint | Description |
|---|---|---|---|
| id | CHAR(36) | PK | Product ID |
| business_id | CHAR(36) | FK | Business |
| category_id | CHAR(36) | FK, NULL | Kategori |
| name | VARCHAR(150) | NOT NULL | Nama produk |
| sku | VARCHAR(100) | NULL | SKU |
| barcode | VARCHAR(100) | NULL | Barcode |
| description | TEXT | NULL | Deskripsi |
| image_url | VARCHAR(500) | NULL | URL gambar |
| purchase_price | BIGINT | NOT NULL | Harga modal saat ini |
| selling_price | BIGINT | NOT NULL | Harga jual |
| unit | VARCHAR(30) | NOT NULL | Satuan |
| minimum_stock | DECIMAL(18,3) | NOT NULL | Batas stok minimum |
| status | VARCHAR(20) | NOT NULL | ACTIVE / INACTIVE |
| created_at | DATETIME(3) | NOT NULL | Waktu dibuat |
| updated_at | DATETIME(3) | NOT NULL | Waktu diubah |

Rules:
- Harga modal dan harga jual tidak boleh negatif.
- Minimum stock tidak boleh negatif.
- SKU boleh kosong.
- Barcode boleh kosong.
- SKU dan barcode harus unik dalam business jika diisi.
- Kategori harus berasal dari business yang sama.
- Produk yang sudah digunakan dalam transaksi tidak boleh dihapus permanen.

Catatan: Jika SKU atau barcode boleh NULL, unique constraint MySQL tetap mengizinkan beberapa nilai NULL. Backend harus tetap melakukan validasi nilai non-NULL.

---

# 5.6. Inventory Module

## Table: inventories

Menyimpan jumlah stok terkini per produk dan toko.

| Column | Type | Constraint | Description |
|---|---|---|---|
| id | CHAR(36) | PK | Inventory ID |
| business_id | CHAR(36) | FK | Business |
| store_id | CHAR(36) | FK | Store |
| product_id | CHAR(36) | FK | Product |
| quantity | DECIMAL(18,3) | NOT NULL | Jumlah stok |
| updated_at | DATETIME(3) | NOT NULL | Waktu diubah |

Constraint:

```sql
UNIQUE (store_id, product_id)
```

Rules:
- Stok tidak boleh negatif.
- Setiap kombinasi produk dan store hanya memiliki satu inventory.
- Ketika produk baru dibuat, sistem langsung membuat record `inventories` dengan `quantity = 0` untuk toko utama secara atomik dalam satu database transaction (jika pembuatan inventory gagal, pembuatan produk dibatalkan).
- Nilai stok harus sesuai dengan seluruh stock movement yang tercatat.

## Table: stock_movements

Menyimpan riwayat perubahan stok.

| Column | Type | Constraint | Description |
|---|---|---|---|
| id | CHAR(36) | PK | Movement ID |
| business_id | CHAR(36) | FK | Business |
| store_id | CHAR(36) | FK | Store |
| product_id | CHAR(36) | FK | Product |
| movement_type | VARCHAR(30) | NOT NULL | Jenis pergerakan |
| quantity | DECIMAL(18,3) | NOT NULL | Jumlah perubahan absolut |
| quantity_before | DECIMAL(18,3) | NOT NULL | Stok sebelum |
| quantity_after | DECIMAL(18,3) | NOT NULL | Stok sesudah |
| reference_type | VARCHAR(30) | NULL | Sumber perubahan |
| reference_id | CHAR(36) | NULL | ID sumber |
| notes | TEXT | NULL | Catatan |
| created_by | CHAR(36) | FK users.id | Pengguna |
| created_at | DATETIME(3) | NOT NULL | Waktu dibuat |

Jenis movement MVP:

```text
STOCK_IN
STOCK_OUT
SALE
SALE_VOID
ADJUSTMENT
```

*(Tipe tambahan seperti `PURCHASE`, `TRANSFER_IN`, dan `TRANSFER_OUT` dicadangkan untuk pengembangan pasca-MVP).*

Aturan:
- Quantity harus lebih besar dari nol.
- Quantity_before dan quantity_after wajib disimpan.
- Movement tidak boleh diedit setelah dibuat.
- Movement tidak boleh dihapus untuk memperbaiki kesalahan.
- Koreksi dilakukan melalui movement baru.
- Reference type dan reference ID digunakan untuk menelusuri sumber perubahan.

Contoh:

```text
Stock Before : 10
Movement     : SALE
Quantity     : 2
Stock After  : 8
```

---

## Table: document_counters

Menyimpan counter penomoran dokumen harian per bisnis agar aman terhadap concurrent requests (tanpa `COUNT(*) + 1`).

| Column | Type | Constraint | Description |
|---|---|---|---|
| business_id | CHAR(36) | PK, FK | Business |
| document_type | VARCHAR(20) | PK | `TRX` / `INC` / `EXP` |
| counter_date | DATE | PK | Tanggal sesuai timezone bisnis |
| last_number | INT | NOT NULL | Nomor urut terakhir |
| updated_at | DATETIME(3) | NOT NULL | Waktu diubah |

Primary key gabungan: `PRIMARY KEY (business_id, document_type, counter_date)`.

Mekanisme aman concurrency di dalam database transaction:
1. Hitung `counter_date` (`YYYY-MM-DD`) berdasarkan timezone bisnis (`businesses.timezone`).
2. Jalankan atomic upsert:
   `INSERT INTO document_counters (business_id, document_type, counter_date, last_number, updated_at) VALUES (?, ?, ?, 1, UTC_TIMESTAMP(3)) ON DUPLICATE KEY UPDATE last_number = LAST_INSERT_ID(last_number + 1), updated_at = UTC_TIMESTAMP(3)`
   lalu ambil `SELECT LAST_INSERT_ID()`.
3. Format nomor dokumen: `<PREFIX>-<YYYYMMDD>-<0001>` (contoh: `TRX-20261214-0001`, `INC-20261214-0001`, `EXP-20261214-0001`).

---

# 5.7. POS and Transaction Module

## Table: sales

Menyimpan transaksi penjualan.

| Column | Type | Constraint | Description |
|---|---|---|---|
| id | CHAR(36) | PK | Sale ID |
| business_id | CHAR(36) | FK | Business |
| store_id | CHAR(36) | FK | Store |
| cashier_id | CHAR(36) | FK users.id | Kasir |
| customer_id | CHAR(36) | FK, NULL | Pelanggan |
| transaction_number | VARCHAR(50) | NOT NULL | Nomor transaksi |
| subtotal | BIGINT | NOT NULL | Total sebelum diskon & pajak |
| discount_amount | BIGINT | NOT NULL | Total diskon transaksi |
| tax_percentage_snapshot | DECIMAL(5,2) | NOT NULL | Persentase pajak saat transaksi |
| tax_amount | BIGINT | NOT NULL | Total pajak |
| grand_total | BIGINT | NOT NULL | Total akhir |
| notes | TEXT | NULL | Catatan |
| status | VARCHAR(20) | NOT NULL | COMPLETED / VOIDED |
| idempotency_key | VARCHAR(100) | NOT NULL | Kunci request |
| request_hash | VARCHAR(64) | NOT NULL | Hash payload checkout |
| voided_at | DATETIME(3) | NULL | Waktu pembatalan |
| voided_by | CHAR(36) | FK users.id, NULL | Pembatal |
| void_reason | TEXT | NULL | Alasan |
| created_at | DATETIME(3) | NOT NULL | Waktu dibuat |
| updated_at | DATETIME(3) | NOT NULL | Waktu diubah |

Constraint:

```sql
UNIQUE (business_id, transaction_number)

UNIQUE (business_id, idempotency_key)
```

Rules:
- Nomor transaksi unik dalam business.
- Idempotency key unik dalam business.
- Grand total tidak boleh negatif.
- Cashier harus memiliki membership aktif.
- Store harus berasal dari business yang sama.
- Transaksi yang selesai tidak boleh dihapus.
- Pembatalan harus memiliki alasan.
- `total_paid` tidak disimpan pada `sales` (dihitung dari penjumlahan `payments.amount` yang berstatus `RECORDED`).
- `payment_status` tidak diperlukan pada MVP karena checkout wajib dibayar lunas (`SUM(payments.amount) == grand_total`).

## Table: sale_items

Menyimpan detail produk dalam transaksi.

| Column | Type | Constraint | Description |
|---|---|---|---|
| id | CHAR(36) | PK | Sale item ID |
| sale_id | CHAR(36) | FK | Sale |
| product_id | CHAR(36) | FK | Product |
| product_name_snapshot | VARCHAR(150) | NOT NULL | Nama saat transaksi |
| sku_snapshot | VARCHAR(100) | NULL | SKU saat transaksi |
| unit_snapshot | VARCHAR(30) | NOT NULL | Satuan saat transaksi |
| quantity | DECIMAL(18,3) | NOT NULL | Quantity |
| selling_price_snapshot | BIGINT | NOT NULL | Harga jual saat transaksi |
| cost_price_snapshot | BIGINT | NOT NULL | Harga modal saat transaksi |
| discount_amount | BIGINT | NOT NULL | Diskon item |
| subtotal | BIGINT | NOT NULL | Subtotal item |
| is_restocked | BOOLEAN | NULL | Keputusan restock saat void |
| created_at | DATETIME(3) | NOT NULL | Waktu dibuat |

Rules:
- Nama produk disimpan sebagai snapshot.
- SKU disimpan sebagai snapshot.
- Harga jual disimpan sebagai snapshot.
- Harga modal disimpan sebagai snapshot.
- Quantity harus lebih besar dari nol.
- Product ID boleh dipertahankan sebagai referensi historis.
- Detail transaksi tidak boleh diubah setelah transaksi selesai.
- Saat transaksi di-void, `is_restocked` diisi `TRUE` jika item dikembalikan ke stok atau `FALSE` jika tidak dikembalikan.

Rumus:

```text
Item Subtotal =
ROUND_HALF_UP(quantity * selling_price_snapshot)
- discount_amount
```

Pembulatan hasil perkalian `quantity` dan harga dilakukan **per item** menggunakan metode **Half-Up** dengan aritmetika desimal yang akurat (dilarang menggunakan `float32`/`float64`).

## Table: payment_methods

Menyimpan metode pembayaran yang tersedia untuk business.

| Column | Type | Constraint | Description |
|---|---|---|---|
| id | CHAR(36) | PK | Payment Method ID |
| business_id | CHAR(36) | FK | Business |
| code | VARCHAR(30) | NOT NULL | Kode |
| name | VARCHAR(100) | NOT NULL | Nama |
| status | VARCHAR(20) | NOT NULL | ACTIVE / INACTIVE |
| created_at | DATETIME(3) | NOT NULL | Waktu dibuat |

Constraint:

```sql
UNIQUE (business_id, code)
```

Contoh metode:

```text
CASH
BANK_TRANSFER
QRIS
DEBIT_CARD
E_WALLET
OTHER
```

## Table: payments

Menyimpan pencatatan pembayaran manual untuk transaksi.

| Column | Type | Constraint | Description |
|---|---|---|---|
| id | CHAR(36) | PK | Payment ID |
| business_id | CHAR(36) | FK | Business |
| sale_id | CHAR(36) | FK | Sale |
| payment_method_id | CHAR(36) | FK | Metode pembayaran |
| amount | BIGINT | NOT NULL | Jumlah yang dialokasikan |
| cash_received | BIGINT | NULL | Uang tunai yang diterima |
| change_amount | BIGINT | NOT NULL | Kembalian |
| reference_number | VARCHAR(100) | NULL | Nomor referensi |
| notes | TEXT | NULL | Catatan |
| status | VARCHAR(20) | NOT NULL | RECORDED / VOIDED |
| received_by | CHAR(36) | FK users.id | Penerima |
| created_at | DATETIME(3) | NOT NULL | Waktu dibuat |

Rules:
- Amount harus lebih besar dari nol.
- Payment method harus berasal dari business yang sama.
- Total pembayaran aktif harus sama dengan grand_total ketika checkout selesai.
- Pembayaran cash harus memiliki informasi cash_received.
- Kembalian hanya berlaku untuk pembayaran cash.
- Pembayaran non-tunai hanya dicatat secara manual.
- Sistem tidak memverifikasi transaksi QRIS atau transfer bank.

Contoh split payment:

```text
Grand Total: Rp100.000

Payment 1:
Method       : CASH
Amount       : Rp40.000
Cash Received: Rp50.000
Change       : Rp10.000

Payment 2:
Method       : QRIS
Amount       : Rp60.000
Cash Received: NULL
Change       : Rp0

Total Allocated: Rp100.000
```

Penting: `amount` adalah nilai yang dialokasikan untuk melunasi transaksi, bukan jumlah uang fisik yang diterima sebelum kembalian.

---

# 5.8. Finance Module

## Table: income_categories

| Column | Type | Constraint | Description |
|---|---|---|---|
| id | CHAR(36) | PK | Category ID |
| business_id | CHAR(36) | FK | Business |
| name | VARCHAR(100) | NOT NULL | Nama kategori |
| status | VARCHAR(20) | NOT NULL | ACTIVE / INACTIVE |
| created_at | DATETIME(3) | NOT NULL | Waktu dibuat |

Constraint:

```sql
UNIQUE (business_id, name)
```

## Table: incomes

Menyimpan pemasukan manual selain penjualan.

| Column | Type | Constraint | Description |
|---|---|---|---|
| id | CHAR(36) | PK | Income ID |
| business_id | CHAR(36) | FK | Business |
| store_id | CHAR(36) | FK, NULL | Store |
| category_id | CHAR(36) | FK, NULL | Kategori |
| income_number | VARCHAR(50) | NOT NULL | Nomor pemasukan |
| source_type | VARCHAR(20) | NOT NULL | MANUAL |
| amount | BIGINT | NOT NULL | Nominal |
| description | TEXT | NULL | Deskripsi |
| income_date | DATE | NOT NULL | Tanggal pemasukan |
| status | VARCHAR(20) | NOT NULL | ACTIVE / VOIDED |
| created_by | CHAR(36) | FK users.id | Pembuat |
| created_at | DATETIME(3) | NOT NULL | Waktu dibuat |
| updated_at | DATETIME(3) | NOT NULL | Waktu diubah |

Constraint:

```sql
UNIQUE (business_id, income_number)
```

Rules:
- Pemasukan dari penjualan tidak dibuat sebagai pemasukan manual.
- Penjualan dihitung langsung dari tabel sales.
- Amount harus lebih besar dari nol.
- Income voided tidak masuk laporan.

## Table: expense_categories

| Column | Type | Constraint | Description |
|---|---|---|---|
| id | CHAR(36) | PK | Category ID |
| business_id | CHAR(36) | FK | Business |
| name | VARCHAR(100) | NOT NULL | Nama kategori |
| status | VARCHAR(20) | NOT NULL | ACTIVE / INACTIVE |
| created_at | DATETIME(3) | NOT NULL | Waktu dibuat |

Contoh kategori:
- Operational.
- Salary.
- Electricity.
- Internet.
- Rent.
- Transportation.
- Marketing.
- Maintenance.
- Other.

## Table: expenses

| Column | Type | Constraint | Description |
|---|---|---|---|
| id | CHAR(36) | PK | Expense ID |
| business_id | CHAR(36) | FK | Business |
| store_id | CHAR(36) | FK, NULL | Store |
| category_id | CHAR(36) | FK | Kategori |
| expense_number | VARCHAR(50) | NOT NULL | Nomor pengeluaran |
| amount | BIGINT | NOT NULL | Nominal |
| description | TEXT | NULL | Deskripsi |
| expense_date | DATE | NOT NULL | Tanggal pengeluaran |
| payment_method | VARCHAR(30) | NULL | Metode pembayaran |
| attachment_url | VARCHAR(500) | NULL | Bukti transaksi |
| status | VARCHAR(20) | NOT NULL | ACTIVE / VOIDED |
| created_by | CHAR(36) | FK users.id | Pembuat |
| created_at | DATETIME(3) | NOT NULL | Waktu dibuat |
| updated_at | DATETIME(3) | NOT NULL | Waktu diubah |

Constraint:

```sql
UNIQUE (business_id, expense_number)
```

Rules:
- Amount harus lebih besar dari nol.
- Expense voided tidak masuk laporan.
- Pengeluaran pembelian stok harus ditangani dengan benar agar tidak menghitung biaya dua kali.
- Lampiran tidak disimpan sebagai BLOB.

---

# 5.9. Customer Module

## Table: customers

| Column | Type | Constraint | Description |
|---|---|---|---|
| id | CHAR(36) | PK | Customer ID |
| business_id | CHAR(36) | FK businesses.id | Business |
| customer_code | VARCHAR(30) | NULL, UNIQUE per business | Kode otomatis (`CUS-0001`) |
| name | VARCHAR(150) | NOT NULL | Nama |
| phone | VARCHAR(30) | NULL | Nomor telepon |
| email | VARCHAR(255) | NULL | Email |
| address | TEXT | NULL | Alamat |
| notes | TEXT | NULL | Catatan |
| is_active | BOOLEAN | NOT NULL DEFAULT TRUE | Status aktif/nonaktif |
| created_at | DATETIME(3) | NOT NULL | Waktu dibuat |
| updated_at | DATETIME(3) | NOT NULL | Waktu diubah |

Rules:
- Customer hanya dapat digunakan oleh business pemiliknya (`fk_sales_business_customer` pada `sales(business_id, customer_id)`).
- Customer dapat memiliki banyak transaksi dan tidak dihapus permanen jika sudah memiliki transaksi (gunakan `is_active = FALSE`).
- Transaksi boleh tidak memiliki customer (`sales.customer_id` nullable), dan customer inactive tidak boleh dipilih pada transaksi baru.

---

# 5.10. Audit Module

## Table: audit_logs

| Column | Type | Constraint | Description |
|---|---|---|---|
| id | CHAR(36) | PK | Audit ID |
| business_id | CHAR(36) | FK | Business |
| user_id | CHAR(36) | FK users.id | Pelaku |
| action | VARCHAR(100) | NOT NULL | Aksi |
| entity_type | VARCHAR(100) | NOT NULL | Jenis entitas |
| entity_id | CHAR(36) | NULL | ID entitas |
| old_value | JSON | NULL | Data sebelum |
| new_value | JSON | NULL | Data sesudah |
| ip_address | VARCHAR(45) | NULL | IP address |
| created_at | DATETIME(3) | NOT NULL | Waktu dibuat |

Contoh action:

```text
PRODUCT_CREATED
PRODUCT_UPDATED
STOCK_ADJUSTED
SALE_CREATED
SALE_VOIDED
EXPENSE_CREATED
EXPENSE_VOIDED
MEMBER_ROLE_CHANGED
```

Rules:
- Audit log bersifat append-only.
- Jangan mengizinkan pengguna biasa mengubah atau menghapus audit log.
- Jangan menyimpan password, session token, atau secret dalam audit log.

---

# 5.11. Notification Module

## Table: notifications

| Column | Type | Constraint | Description |
|---|---|---|---|
| id | CHAR(36) | PK | Notification ID |
| business_id | CHAR(36) | FK | Business |
| user_id | CHAR(36) | FK users.id | Penerima |
| title | VARCHAR(150) | NOT NULL | Judul |
| message | TEXT | NOT NULL | Pesan |
| type | VARCHAR(50) | NOT NULL | Jenis |
| read_at | DATETIME(3) | NULL | Waktu dibaca |
| created_at | DATETIME(3) | NOT NULL | Waktu dibuat |

Contoh:
- Low stock.
- Out of stock.
- Transaction completed.
- Expense recorded.

---

# 6. Future Module Database Design

Tabel berikut tidak wajib dibuat pada MVP.

Tabel dapat ditambahkan ketika fitur terkait mulai dikembangkan.

## 6.1. Supplier

### suppliers

- `id` (`CHAR(36)` PK)
- `business_id` (`CHAR(36)` FK `businesses.id`)
- `supplier_code` (`VARCHAR(30)` NULL, UNIQUE per business, otomatis `SUP-0001`)
- `name` (`VARCHAR(150)` NOT NULL)
- `contact_person` (`VARCHAR(150)` NULL)
- `phone` (`VARCHAR(30)` NULL)
- `email` (`VARCHAR(255)` NULL)
- `address` (`TEXT` NULL)
- `notes` (`TEXT` NULL)
- `is_active` (`BOOLEAN` NOT NULL DEFAULT TRUE)
- `created_at` (`DATETIME(3)` NOT NULL)
- `updated_at` (`DATETIME(3)` NOT NULL)

## 6.2. Purchase (Phase 8 Implemented)

### purchases
- `id` (`CHAR(36)` PK)
- `business_id` (`CHAR(36)` FK `businesses.id`)
- `store_id` (`CHAR(36)` FK `stores.id`)
- `supplier_id` (`CHAR(36)` FK `suppliers(business_id, id)`)
- `purchase_number` (`VARCHAR(50)` UNIQUE per business, format `PUR-YYYYMMDD-0001`)
- `purchase_date` (`DATE` NOT NULL)
- `status` (`VARCHAR(30)`: `DRAFT`, `PARTIALLY_RECEIVED`, `RECEIVED`, `CANCELLED`)
- `payment_status` (`VARCHAR(30)`: `UNPAID`, `PARTIALLY_PAID`, `PAID`)
- `subtotal` (`BIGINT`), `grand_total` (`BIGINT`), `paid_amount` (`BIGINT`)
- `notes`, `created_by`, `cancelled_at`, `cancelled_by`, `cancel_reason`, `created_at`, `updated_at`

### purchase_items
- `id`, `purchase_id`, `product_id`, `product_name_snapshot`, `sku_snapshot`, `unit_snapshot`, `quantity` (`DECIMAL(18,3)`), `received_quantity` (`DECIMAL(18,3)`), `unit_cost` (`BIGINT`), `subtotal` (`BIGINT`), `created_at`, `updated_at`

### purchase_receipts & purchase_receipt_items
- Mencatat penerimaan barang parsial maupun penuh (`RCV-YYYYMMDD-0001`) dan menambah stok melalui `stock_movements` (`STOCK_IN`, `reference_type = 'PURCHASE'`, `reference_id = purchase_id`).

### purchase_payments
- Mencatat pembayaran manual ke supplier (`CASH`, `BANK_TRANSFER`, `QRIS`, `DEBIT_CARD`, `E_WALLET`, `OTHER`) tanpa membuat expense otomatis agar tidak terjadi double counting pada laporan keuangan.

## 6.3. Multi-Store & Stock Transfer (Phase 9 Implemented)

### user_store_access
- `id` (`CHAR(36)` PK), `business_id` (`CHAR(36)` FK), `user_id` (`CHAR(36)` FK), `store_id` (`CHAR(36)` FK), `created_at` (`DATETIME(3)`).
- Mengatur akses toko untuk role `CASHIER`; `OWNER` memiliki akses ke seluruh toko dalam business.

### stock_transfers & stock_transfer_items
- `stock_transfers`: `id`, `business_id`, `from_store_id`, `to_store_id`, `transfer_number` (`TRF-YYYYMMDD-0001`), `transfer_date`, `status` (`DRAFT`, `IN_TRANSIT`, `COMPLETED`, `CANCELLED`), `notes`, `created_by`, `dispatched_by`, `dispatched_at`, `received_by`, `received_at`, `cancelled_by`, `cancelled_at`, `cancel_reason`.
- `stock_transfer_items`: `id`, `transfer_id`, `product_id`, `product_name_snapshot`, `sku_snapshot`, `unit_snapshot`, `quantity` (`DECIMAL(18,3)`).
- Dispatch mengurangi stok toko asal (`STOCK_OUT`); Receive menambah stok toko tujuan (`STOCK_IN`); pembatalan saat `IN_TRANSIT` mengembalikan stok ke toko asal (`STOCK_IN`).

## 6.4. Operational, Finance & Loyalty Extensions (Implemented)

### Column Extensions on Existing Tables
- `businesses`: `business_model` (`VARCHAR(40)`, default `'RETAIL'`), `enable_consignment` (`BOOLEAN`, default `FALSE`), `enable_batch_expiry` (`BOOLEAN`, default `FALSE`), `auto_open_cash_drawer` (`BOOLEAN`, default `FALSE`).
- `incomes` & `expenses`: `cash_account_id` (`CHAR(36)` NULL, relasi ke `cash_accounts.id`).
- `sales`: `shift_id` (`CHAR(36)` NULL), `promo_id` (`CHAR(36)` NULL), `promo_code_snapshot` (`VARCHAR(50)` NULL), `points_earned` (`INT`), `points_redeemed` (`INT`), `points_discount` (`BIGINT`).
- `customers`: `loyalty_points` (`INT`), `lifetime_points` (`INT`), `loyalty_tier` (`VARCHAR(20)`, default `'BRONZE'`).

### cash_accounts & account_mutations
- `cash_accounts`: `id`, `business_id`, `store_id` (NULL = level bisnis), `name`, `account_type` (`CASH` / bank), `account_number`, `current_balance` (`BIGINT`), `is_active`, `created_at`, `updated_at`.
- `account_mutations`: `id`, `business_id`, `account_id`, `mutation_type`, `amount` (`BIGINT`), `balance_before` (`BIGINT`), `balance_after` (`BIGINT`), `reference_type`, `reference_id`, `notes`, `created_by`, `created_at`.

### store_budgets
- `id`, `business_id`, `store_id`, `budget_month` (`CHAR(7)`, `YYYY-MM`), `revenue_target` (`BIGINT`), `expense_budget` (`BIGINT`), `notes`, `created_by`, `created_at`, `updated_at`.
- `UNIQUE (business_id, store_id, budget_month)`.

### cashier_shifts & shift_cash_movements
- `cashier_shifts`: `id`, `business_id`, `store_id`, `cashier_id`, `status` (`OPEN` / `CLOSED`), `opening_cash` (`BIGINT`), `expected_cash` (`BIGINT`), `actual_cash` (`BIGINT` NULL), `cash_difference` (`BIGINT` NULL), `total_cash_sales` (`BIGINT`), `total_non_cash_sales` (`BIGINT`), `transaction_count` (`INT`), `deposit_account_id` (`CHAR(36)` NULL), `notes`, `opened_at`, `closed_at`, `closed_by`.
- `shift_cash_movements`: `id`, `business_id`, `shift_id`, `movement_type` (setoran ke owner / kas masuk / kas keluar), `amount` (`BIGINT`), `target_account_id` (`CHAR(36)` NULL), `notes`, `created_by`, `created_at`.

### promotions
- `id`, `business_id`, `store_id` (`CHAR(36)` NULL = semua cabang), `code` (`VARCHAR(50)` NULL, UNIQUE per business), `name`, `promo_type`, `discount_value` (`BIGINT`), `min_purchase` (`BIGINT`), `max_discount` (`BIGINT` NULL), `bundle_product_id` (`CHAR(36)` NULL), `bundle_min_qty` (`DECIMAL(18,3)` NULL), `bundle_price` (`BIGINT` NULL), `applicable_days` (`VARCHAR(30)` NULL), `start_date`, `end_date`, `usage_limit` (`INT` NULL), `used_count` (`INT`), `is_active`, `created_at`, `updated_at`.

### loyalty_settings & customer_point_logs
- `loyalty_settings`: `business_id` (PK), `is_enabled`, `earn_amount_per_point` (`BIGINT`), `redeem_value_per_point` (`BIGINT`), `silver_min_points`, `gold_min_points`, `platinum_min_points`, `updated_at`.
- `customer_point_logs`: `id`, `business_id`, `customer_id`, `sale_id` (`CHAR(36)` NULL), `log_type`, `points` (`INT`), `notes`, `created_by`, `created_at`.

### inventory_batches
- `id`, `business_id`, `store_id`, `product_id`, `batch_number` (`VARCHAR(80)`), `expiry_date` (`DATE`), `quantity` (`DECIMAL(18,3)`), `notes`, `created_by`, `created_at`, `updated_at`.

### cashier_schedules
- `id`, `business_id`, `store_id`, `user_id`, `shift_date` (`DATE`), `shift_name`, `start_time`, `end_time`, `status` (`SCHEDULED`, dll.), `notes`, `created_by`, `created_at`, `updated_at`.

### consignments & consignment_items
- `consignments`: `id`, `business_id`, `store_id`, `supplier_id`, `consignment_number` (`VARCHAR(50)`, UNIQUE per business), `status` (`ACTIVE`, dll.), `notes`, `created_by`, `created_at`, `updated_at`.
- `consignment_items`: `id`, `consignment_id`, `product_id`, `qty_received` (`DECIMAL(18,3)`), `qty_sold` (`DECIMAL(18,3)`), `qty_returned` (`DECIMAL(18,3)`), `unit_cost` (`BIGINT`), `subtotal_settled` (`BIGINT`).

### membership_permission_overrides
- `membership_id` (`CHAR(36)` FK `memberships.id`), `permission_code` (`VARCHAR(100)`), `allowed` (`BOOLEAN`).
- `PRIMARY KEY (membership_id, permission_code)`.

## 6.3. Employee

### employees

- id
- business_id
- user_id
- store_id
- employee_number
- name
- phone
- position
- status
- created_at
- updated_at

### attendance

- id
- business_id
- employee_id
- clock_in
- clock_out
- status
- notes
- created_at

## 6.4. Subscription

Belum termasuk versi 1.0.

Jika monetisasi SaaS akan diaktifkan, desain tabel berikut dapat ditambahkan:

- subscription_plans
- subscriptions
- subscription_invoices
- subscription_payments

Jangan membuat tabel tersebut sebelum fitur subscription dibutuhkan.

## 6.5. Payment Gateway

Belum termasuk versi 1.0.

Jika payment gateway diintegrasikan di masa depan, buat tabel terpisah untuk:
- gateway_transactions
- payment_webhook_events
- gateway_payment_attempts

Jangan mencampur pencatatan pembayaran manual dengan data transaksi provider eksternal.

---

# 7. Indexing Strategy

Index diperlukan untuk mempercepat query yang sering dilakukan.

| Table | Index | Purpose |
|---|---|---|
| users | email UNIQUE | Login |
| sessions | token_hash UNIQUE | Session lookup |
| memberships | business_id, user_id UNIQUE | Membership lookup |
| stores | business_id, code UNIQUE | Store lookup |
| products | business_id, sku UNIQUE | SKU lookup |
| products | business_id, barcode UNIQUE | Barcode lookup |
| products | business_id, status | Product listing |
| inventories | store_id, product_id UNIQUE | Stock lookup |
| stock_movements | business_id, store_id, created_at | Stock history |
| stock_movements | reference_type, reference_id | Movement lookup |
| sales | business_id, transaction_number UNIQUE | Transaction lookup |
| sales | business_id, created_at | Transaction history |
| sales | store_id, created_at | Store report |
| sale_items | sale_id | Transaction detail |
| payments | sale_id | Payment lookup |
| expenses | business_id, expense_number UNIQUE | Expense number lookup |
| expenses | business_id, expense_date | Expense report |
| incomes | business_id, income_number UNIQUE | Income number lookup |
| incomes | business_id, income_date | Income report |
| audit_logs | business_id, created_at | Audit history |

Jangan membuat index berlebihan. Index tambahan harus berdasarkan pola query yang benar-benar digunakan.

---

# 8. Important Database Constraints

Selain foreign key, developer harus menerapkan validasi berikut.

## 8.1. Product Constraints

```text
purchase_price >= 0
selling_price >= 0
minimum_stock >= 0
```

## 8.2. Inventory Constraints

```text
quantity >= 0
```

## 8.3. Sale Constraints

```text
subtotal >= 0
discount_amount >= 0
tax_amount >= 0
grand_total >= 0
```

## 8.4. Sale Item Constraints

```text
quantity > 0
selling_price_snapshot >= 0
cost_price_snapshot >= 0
discount_amount >= 0
subtotal >= 0
```

## 8.5. Payment Constraints

```text
amount > 0
cash_received >= 0
change_amount >= 0
```

## 8.6. Finance Constraints

```text
income.amount > 0
expense.amount > 0
```

Gunakan MySQL CHECK constraint untuk validasi sederhana jika didukung oleh versi database yang digunakan. Validasi business rule tetap wajib dilakukan pada service layer.

---

# 9. Cross-Business Data Integrity

Foreign key biasa hanya memastikan bahwa sebuah ID ada. Foreign key tersebut tidak otomatis memastikan bahwa dua data berasal dari business yang sama.

Contoh masalah:

```text
Sale Business A
  |
  +-- Product Business B
```

Kondisi seperti ini tidak boleh terjadi.

Solusi:

1. Backend wajib memvalidasi business ownership.
2. Repository wajib menggunakan `business_id` dalam query.
3. Gunakan composite unique key pada pasangan `(business_id, id)` jika diperlukan.
4. Gunakan composite foreign key untuk relasi penting yang harus dijamin database.

Contoh pendekatan:

```sql
ALTER TABLE products
ADD UNIQUE KEY uq_products_business_id_id
(business_id, id);
```

Kemudian tabel yang mereferensikan produk dapat memiliki:

```sql
FOREIGN KEY (business_id, product_id)
REFERENCES products (business_id, id)
```

Terapkan pendekatan yang sama pada store, category, payment method, dan entitas bisnis lainnya jika diperlukan.

Jangan hanya mengandalkan validasi frontend.

---

# 10. Transaction and Data Consistency Rules

## 10.1. Product Creation

```text
BEGIN
  Insert Product
COMMIT
```

## 10.2. Stock In

```text
BEGIN
  Lock Inventory
  Update Inventory
  Insert Stock Movement
COMMIT
```

## 10.3. POS Checkout

```text
BEGIN
  Check Idempotency Key
  Validate Product
  Lock Inventory
  Validate Stock
  Create Sale
  Create Sale Items
  Create Payments
  Update Inventory
  Create Stock Movements
COMMIT
```

Jika satu operasi gagal, rollback semuanya.

## 10.4. Transaction Void

```text
BEGIN
  Lock Sale
  Validate Sale Status
  Update Sale Status to VOIDED + Void Payments
  For Each Sale Item:
    Update sale_items.is_restocked
    If is_restocked = TRUE:
      Restore Inventory + Insert Stock Movement (SALE_VOID)
  Insert Audit Log (SALE_VOIDED)
COMMIT
```

Jangan menghapus transaksi dan detailnya untuk melakukan pembatalan.

---

# 11. Financial Data Rules

Database ini menggunakan pendekatan laporan keuangan manajemen sederhana, bukan general ledger double-entry.

## 11.1. Sales Revenue (Net Sales)

Revenue dihitung dari penjualan bersih (tidak termasuk pajak) transaksi yang valid (`COMPLETED`):

```text
Net Sales =
SUM(sales.subtotal - sales.discount_amount)
WHERE sales.status = 'COMPLETED'
```

## 11.2. COGS

```text
COGS =
SUM(
  sale_items.quantity
  * sale_items.cost_price_snapshot
)
```

Hanya item dari transaksi yang masih valid yang dihitung.

## 11.3. Other Income

```text
Other Income =
SUM(incomes.amount)
WHERE incomes.status = 'ACTIVE'
```

## 11.4. Expenses

```text
Expenses =
SUM(expenses.amount)
WHERE expenses.status = 'ACTIVE'
```

## 11.5. Net Profit

```text
Net Profit =
Sales Revenue
- COGS
+ Other Income
- Expenses
```

Catatan:
- Jangan memasukkan pendapatan penjualan ke tabel incomes sebagai pemasukan manual.
- Jangan menghitung pembelian persediaan sebagai biaya operasional sekaligus menghitung COGS untuk barang yang sama.
- Laporan ini belum merupakan laporan akuntansi formal.

---

# 12. Database Migration Structure

Gunakan golang-migrate.

Struktur:

```text
migrations/
│
├── 000001_create_users.up.sql
├── 000001_create_users.down.sql
│
├── 000002_create_tenants_businesses.up.sql
├── 000002_create_tenants_businesses.down.sql
│
├── 000003_create_memberships.up.sql
├── 000003_create_memberships.down.sql
│
├── 000004_create_rbac.up.sql
├── 000004_create_rbac.down.sql
│
├── 000005_create_stores.up.sql
├── 000005_create_stores.down.sql
│
├── 000006_create_products.up.sql
├── 000006_create_products.down.sql
│
├── 000007_create_inventory.up.sql
├── 000007_create_inventory.down.sql
│
├── 000008_create_sales.up.sql
├── 000008_create_sales.down.sql
│
├── 000009_create_payments.up.sql
├── 000009_create_payments.down.sql
│
├── 000010_create_finance.up.sql
├── 000010_create_finance.down.sql
│
├── 000011_create_customers.up.sql
├── 000011_create_customers.down.sql
│
├── 000012_create_audit_notifications.up.sql
└── 000012_create_audit_notifications.down.sql
```

Setiap migration harus:
- Memiliki urutan yang konsisten.
- Bisa dijalankan dari database kosong.
- Memiliki file down.
- Tidak mengubah data secara sembarangan.
- Diuji sebelum digunakan pada production.

Jangan menggabungkan seluruh schema ke satu migration besar.

---

# 13. Seed Data

Beberapa data bawaan perlu dibuat saat business pertama kali dibuat.

## 13.1. Default Payment Methods

```text
CASH
BANK_TRANSFER
QRIS
DEBIT_CARD
E_WALLET
OTHER
```

Semua metode pembayaran tersebut merupakan metode pencatatan manual.

## 13.2. Default Roles

MVP:
```text
OWNER
CASHIER
```

*(Role tambahan seperti `ADMIN`, `MANAGER`, `INVENTORY_STAFF`, dan `FINANCE_STAFF` ditunda ke pasca-MVP).*

## 13.3. Default Expense Categories

```text
Operational
Salary
Electricity
Internet
Rent
Transportation
Marketing
Maintenance
Other
```

## 13.4. Default Income Categories

```text
Other Income
Service Income
Additional Income
Other
```

Seed harus aman dijalankan lebih dari sekali. Jangan sampai menjalankan seed berulang kali menghasilkan role atau kategori duplikat.

---

# 14. Database Testing Requirements

Sebelum database dinyatakan siap, jalankan pengujian berikut.

## Authentication

- Email tidak boleh duplikat.
- User dapat memiliki beberapa membership.
- Session yang dicabut tidak dapat digunakan.
- Session expired tidak dapat digunakan.

## Tenant

- Business A tidak dapat mengakses data Business B.
- Membership inactive tidak dapat mengakses business.
- User tidak dapat menggunakan store milik business lain.

## Product

- SKU duplikat ditolak.
- Barcode duplikat ditolak.
- Harga negatif ditolak.
- Kategori business lain ditolak.

## Inventory

- Stok tidak boleh negatif.
- Stock in membuat movement.
- Stock out membuat movement.
- Adjustment membuat movement.
- Dua checkout bersamaan tidak boleh menyebabkan stok negatif.

## POS

- Sale harus memiliki sale items.
- Total pembayaran harus sama dengan grand total.
- Checkout gagal tidak boleh meninggalkan data parsial.
- Request checkout duplikat tidak boleh membuat transaksi kedua.
- Harga snapshot tidak berubah ketika harga produk diubah.

## Finance

- Income voided tidak masuk laporan.
- Expense voided tidak masuk laporan.
- Sale voided tidak masuk revenue.
- HPP historis tidak berubah setelah purchase price produk diperbarui.

---

# 15. Recommended Implementation Order

Developer harus membuat tabel dengan urutan berikut agar foreign key tidak bermasalah.

| Order | Module | Tables |
|---:|---|---|
| 1 | Authentication | users, sessions |
| 2 | Tenant | tenants, businesses |
| 3 | Membership | memberships |
| 4 | Authorization | roles, permissions, role_permissions, membership_roles |
| 5 | Store | stores |
| 6 | Product | product_categories, products |
| 7 | Inventory | inventories, stock_movements |
| 8 | POS | sales, sale_items |
| 9 | Payment | payment_methods, payments |
| 10 | Finance | income_categories, incomes, expense_categories, expenses |
| 11 | Customer | customers |
| 12 | Audit | audit_logs |
| 13 | Notification | notifications |

Catatan: Jika tabel memiliki foreign key ke tabel lain, tabel yang direferensikan harus dibuat lebih dahulu.

---

# 16. Definition of Done

Database Design versi 1.0 dianggap siap diimplementasikan jika:

- [ ] Semua tabel MVP sudah ditentukan.
- [ ] Semua primary key sudah ditentukan.
- [ ] Semua foreign key sudah ditentukan.
- [ ] Unique constraint sudah ditentukan.
- [ ] Index utama sudah ditentukan.
- [ ] Aturan tenant isolation sudah ditentukan.
- [ ] Aturan penyimpanan uang sudah ditentukan.
- [ ] Aturan penyimpanan quantity sudah ditentukan.
- [ ] Aturan stock movement sudah ditentukan.
- [ ] Aturan snapshot transaksi sudah ditentukan.
- [ ] Aturan void transaction sudah ditentukan.
- [ ] ERD sudah tersedia.
- [ ] Migration dapat dibuat berdasarkan dokumen.
- [ ] Pengujian integritas data sudah ditentukan.

---

# 17. Final Database Decisions

| Area | Decision |
|---|---|
| Database | MySQL 8.x |
| Storage Engine | InnoDB |
| Primary Key | UUID CHAR(36) |
| Charset | utf8mb4 |
| Monetary | BIGINT IDR |
| Quantity | DECIMAL(18,3) |
| Timestamp | DATETIME(3), UTC |
| Tenant Model | Shared Database |
| Tenant Isolation | business_id |
| Product Stock | Per Store |
| Stock History | stock_movements |
| Sales History | sales + sale_items |
| Product Price History | Snapshot |
| Payment | Manual Recording |
| Transaction Cancellation | VOIDED |
| Migration | golang-migrate |
| ORM/Query | database/sql + sqlc |

**Final principle:** Database harus menjadi sumber kebenaran untuk transaksi, stok, harga historis, dan pencatatan keuangan. Semua perubahan penting harus dapat ditelusuri dan tidak boleh menghilangkan riwayat operasional bisnis.