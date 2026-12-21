# API SPECIFICATION (MVP)
# Business Management SaaS
### POS, Inventory, and Financial Management Platform

**Document Version:** 1.0  
**Base URL (Dev):** `http://localhost:8080/api/v1`  
**References:** [PRD.md](./PRD.md), [TDD.md](./TDD.md), [BUSINESS_RULES.md](./BUSINESS_RULES.md), [DATABASE_DESIGN.md](./DATABASE_DESIGN.md)

---

## 1. Standar Umum API

### 1.1. Autentikasi & Header Wajib
- **Session Cookie:** `session_id=<token>` (`HttpOnly`, `Secure` di production, `SameSite=Lax`).
- **CSRF Header:** `X-CSRF-Token: <token>` wajib untuk semua endpoint mutasi (`POST`, `PATCH`, `PUT`, `DELETE`), kecuali `/auth/login` dan `/auth/register`.
- **Business Context Header:** `X-Business-ID: <business-uuid>` wajib untuk seluruh endpoint operasional bisnis (selain `/auth/*` dan `POST /businesses` / `GET /businesses`).
- **Idempotency Header:** `Idempotency-Key: <unique-key>` wajib pada `POST /pos/checkout`.

### 1.2. Format Response Standar

**Success:**
```json
{
  "success": true,
  "message": "Operation successful",
  "data": {}
}
```

**Pagination:**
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

**Error:**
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

### 1.3. Error Codes Standar
- `VALIDATION_ERROR` (400)
- `UNAUTHORIZED` (401)
- `PASSWORD_CHANGE_REQUIRED` (403 — saat `must_change_password = true`)
- `FORBIDDEN` (403)
- `BUSINESS_ACCESS_DENIED` (403)
- `RESOURCE_NOT_FOUND` (404)
- `DUPLICATE_RESOURCE` (409)
- `DUPLICATE_SKU` (409)
- `DUPLICATE_BARCODE` (409)
- `IDEMPOTENCY_CONFLICT` (409)
- `RATE_LIMIT_EXCEEDED` (429 — maksimal 5 percobaan gagal per 15 menit pada Auth)
- `INSUFFICIENT_STOCK` (422)
- `INVALID_PAYMENT_AMOUNT` (422)
- `TRANSACTION_ALREADY_VOIDED` (422)
- `INTERNAL_SERVER_ERROR` (500)

---

## 2. Daftar Endpoint MVP

### 2.1. Health Check
- `GET /health` — Publik. Mengembalikan status aplikasi & koneksi MySQL.

### 2.2. Authentication & Profile
| Method | Endpoint | Auth | Permission | Keterangan |
|---|---|---|---|---|
| `POST` | `/auth/register` | Publik | - | Registrasi Owner 1-langkah atomik (`name`, `email`, `password`, `password_confirmation`, `business_name`, `business_category`, opsional `phone`, `address`) -> buat User + Tenant + Business + Toko Utama + Membership + Role `OWNER`/`CASHIER` + Session |
| `POST` | `/auth/login` | Publik | - | Login; set `HttpOnly` session cookie + kembalikan flag `must_change_password` |
| `POST` | `/auth/logout` | Session | - | Cabut session (`revoked_at`) & hapus cookie |
| `GET` | `/auth/me` | Session | - | Ambil profil user, daftar membership bisnis, dan permission |
| `PATCH` | `/auth/profile` | Session | - | Ubah `name` dan/atau `avatar_url` |
| `POST` | `/auth/change-password` | Session | - | Ubah password (`old_password`, `new_password`); reset `must_change_password = false` |

### 2.3. Business & Store
| Method | Endpoint | Header | Permission | Keterangan |
|---|---|---|---|---|
| `POST` | `/businesses` | Session | - | Buat bisnis baru + otomatis buat membership `OWNER`, toko utama (`is_primary=true`), seed `payment_methods`, default `income_categories` & `expense_categories` |
| `GET` | `/businesses` | Session | - | Daftar bisnis milik user (untuk Business Switcher) |
| `GET` | `/businesses/{business_id}` | Session | `business.view` | Detail profil bisnis |
| `PATCH` | `/businesses/{business_id}` | Session | `business.manage` | Update profil bisnis & `tax_percentage` (catat audit log) |
| `GET` | `/stores` | `X-Business-ID` | `store.view` | Daftar toko bisnis |
| `GET` | `/stores/{store_id}` | `X-Business-ID` | `store.view` | Detail toko |
| `PATCH` | `/stores/{store_id}` | `X-Business-ID` | `store.manage` | Update informasi toko utama |

### 2.4. Membership & Cashier Onboarding
| Method | Endpoint | Header | Permission | Keterangan |
|---|---|---|---|---|
| `GET` | `/businesses/{business_id}/members` | `X-Business-ID` | `member.view` | Daftar anggota bisnis beserta role |
| `POST` | `/businesses/{business_id}/members` | `X-Business-ID` | `member.manage` | Buat akun anggota (`OWNER`, `STORE_MANAGER`, `WAREHOUSE`, `FINANCE`, `CASHIER`). Set `must_change_password = true` & catat audit log |
| `PATCH` | `/businesses/{business_id}/members/{member_id}` | `X-Business-ID` | `member.manage` | Aktif/nonaktifkan status membership (`ACTIVE`/`INACTIVE`) |
| `GET` | `/businesses/{business_id}/members/{member_id}/stores` | `X-Business-ID` | `member.view` | Daftar akses cabang milik anggota |
| `PUT` | `/businesses/{business_id}/members/{member_id}/stores` | `X-Business-ID` | `member.manage` | Atur daftar cabang yang dapat diakses anggota |
| `GET` | `/businesses/{business_id}/members/{member_id}/permissions` | `X-Business-ID` | `member.view` | Daftar permission efektif & override milik anggota |
| `PUT` | `/businesses/{business_id}/members/{member_id}/permissions` | `X-Business-ID` | `member.manage` | Simpan custom permission override per anggota |

### 2.5. Product & Category
| Method | Endpoint | Header | Permission | Keterangan |
|---|---|---|---|---|
| `GET` | `/categories` | `X-Business-ID` | `product.view` | Daftar kategori produk (`search`, `status`, `page`, `limit`) beserta `product_count` |
| `GET` | `/categories/{category_id}` | `X-Business-ID` | `product.view` | Detail kategori produk |
| `POST` | `/categories` | `X-Business-ID` | `product.create` | Buat kategori produk (audit log) |
| `PATCH` | `/categories/{category_id}` | `X-Business-ID` | `product.update` | Ubah nama/deskripsi/status kategori (audit log) |
| `DELETE` | `/categories/{category_id}` | `X-Business-ID` | `product.delete` | Nonaktifkan kategori (`INACTIVE`, produk tetap aman) + audit log |
| `GET` | `/products` | `X-Business-ID` | `product.view` | List produk (`page`, `limit`, `search`, `category_id`, `status`, `sort_by`) |
| `POST` | `/products` | `X-Business-ID` | `product.create` | Buat produk baru + inisialisasi inventory toko utama `0.000` (atomik) + audit log |
| `GET` | `/products/{product_id}` | `X-Business-ID` | `product.view` | Detail produk (termasuk `stock_quantity` read-only) |
| `PATCH` | `/products/{product_id}` | `X-Business-ID` | `product.update` | Update produk & harga (audit log; tidak mengubah inventory) |
| `DELETE` | `/products/{product_id}` | `X-Business-ID` | `product.delete` | Nonaktifkan produk (`INACTIVE`) + audit log |
| `POST` | `/products/{product_id}/image` *(Post-Phase 3)* | `X-Business-ID` | `product.update` | Upload/ganti gambar produk ke S3-compatible object storage (ditunda hingga storage dikonfigurasi; Phase 3 memakai `image_url` URL eksternal) |

### 2.6. Inventory & Stock Movement
| Method | Endpoint | Header | Permission | Keterangan |
|---|---|---|---|---|
| `GET` | `/inventory/summary` | `X-Business-ID` | `inventory.view` | Ringkasan total produk aktif, stok tersedia, low stock, dan out of stock |
| `GET` | `/inventory/low-stock` | `X-Business-ID` | `inventory.view` | Daftar produk aktif dengan `quantity <= minimum_stock` (`search`, `page`, `limit`) |
| `GET` | `/inventory` | `X-Business-ID` | `inventory.view` | Daftar stok per produk pada toko utama (`search`, `low_stock_only`, `page`, `limit`) |
| `GET` | `/inventory/{product_id}` | `X-Business-ID` | `inventory.view` | Detail stok produk pada toko utama |
| `POST` | `/inventory/stock-in` | `X-Business-ID` | `inventory.stock_in` | Tambah stok (`product_id`, `quantity`, `notes`) -> movement `STOCK_IN` + audit log |
| `POST` | `/inventory/stock-out` | `X-Business-ID` | `inventory.stock_out` | Kurangi stok (`product_id`, `quantity`, `notes` wajib) -> movement `STOCK_OUT` + audit log |
| `POST` | `/inventory/adjustments` | `X-Business-ID` | `inventory.adjust` | Penyesuaian stok fisik (`product_id`, `actual_quantity`, `notes` wajib) -> movement `ADJUSTMENT` + audit log |
| `GET` | `/inventory/movements` | `X-Business-ID` | `inventory.view` | Riwayat pergerakan stok (`product_id`, `movement_type`, `start_date`, `end_date`, `search`, `sort_dir`, `page`, `limit`) |

### 2.7. POS, Payment Methods, & Transactions
| Method | Endpoint | Header | Permission | Keterangan |
|---|---|---|---|---|
| `GET` | `/payment-methods` | `X-Business-ID` | `pos.create` | Daftar metode pembayaran aktif (`CASH`, `BANK_TRANSFER`, `QRIS`, `DEBIT_CARD`, `E_WALLET`, `OTHER`) |
| `GET` | `/pos/products` | `X-Business-ID` | `pos.create` | Katalog produk `ACTIVE` beserta stok terkini toko utama |
| `POST` | `/pos/checkout` | `X-Business-ID` + `Idempotency-Key` | `pos.create` | Proses checkout atomik |
| `GET` | `/transactions` | `X-Business-ID` | `transaction.view_own` / `transaction.view_all` | Riwayat transaksi (Cashier hanya melihat miliknya sendiri) |
| `GET` | `/transactions/{transaction_id}` | `X-Business-ID` | `transaction.view_own` / `transaction.view_all` | Detail transaksi & data struk |
| `POST` | `/transactions/{transaction_id}/void` | `X-Business-ID` | `transaction.void` | Batalkan transaksi dengan opsi restock per item + audit log |

#### Detail Kontrak `POST /pos/checkout`
**Request:**
```json
{
  "store_id": "uuid",
  "discount_type": "FIXED",
  "discount_value": 5000,
  "notes": "Catatan opsional",
  "items": [
    {
      "product_id": "uuid",
      "quantity": "2.000",
      "discount_amount": 0
    }
  ],
  "payments": [
    {
      "payment_method_id": "uuid",
      "amount": 40000,
      "cash_received": 50000,
      "reference_number": null,
      "notes": null
    },
    {
      "payment_method_id": "uuid-qris",
      "amount": 55000,
      "cash_received": null,
      "reference_number": "QRIS-12345",
      "notes": null
    }
  ]
}
```
*(Catatan: `discount_type` bernilai `"NONE"`, `"FIXED"`, atau `"PERCENTAGE"`; `quantity` dikirim sebagai string/desimal agar presisi `DECIMAL(18,3)` terjaga).*

#### Detail Kontrak `POST /transactions/{transaction_id}/void`
**Request:**
```json
{
  "reason": "Salah input item / pelanggan batal beli",
  "items": [
    {
      "sale_item_id": "uuid-item-1",
      "restock": true
    },
    {
      "sale_item_id": "uuid-item-2",
      "restock": false
    }
  ]
}
```

### 2.8. Finance (Income & Expense)
| Method | Endpoint | Header | Permission | Keterangan |
|---|---|---|---|---|
| `GET` | `/finance/overview` | `X-Business-ID` | `finance.view` | Ringkasan Net Sales, COGS, Gross Profit, Other Income, Expenses, Net Profit, Profit Margin |
| `GET` | `/income-categories` | `X-Business-ID` | `finance.view` | Daftar kategori pemasukan |
| `POST` | `/income-categories` | `X-Business-ID` | `income.create` | Buat kategori pemasukan |
| `PATCH` | `/income-categories/{category_id}` | `X-Business-ID` | `income.update` | Ubah/nonaktifkan kategori pemasukan |
| `POST` | `/incomes` | `X-Business-ID` | `income.create` | Catat pemasukan manual (`MANUAL`) + `income_number` + audit log |
| `GET` | `/incomes` | `X-Business-ID` | `finance.view` | Daftar pemasukan manual (`start_date`, `end_date`, `category_id`, `status`) |
| `GET` | `/incomes/{income_id}` | `X-Business-ID` | `finance.view` | Detail pemasukan manual |
| `PATCH` | `/incomes/{income_id}` | `X-Business-ID` | `income.update` | Ubah pemasukan manual (audit log) |
| `POST` | `/incomes/{income_id}/void` | `X-Business-ID` | `income.void` | Batalkan pemasukan manual (`VOIDED`) + audit log |
| `GET` | `/expense-categories` | `X-Business-ID` | `finance.view` | Daftar kategori pengeluaran |
| `POST` | `/expense-categories` | `X-Business-ID` | `expense.create` | Buat kategori pengeluaran |
| `PATCH` | `/expense-categories/{category_id}` | `X-Business-ID` | `expense.update` | Ubah/nonaktifkan kategori pengeluaran |
| `POST` | `/expenses` | `X-Business-ID` | `expense.create` | Catat pengeluaran + `expense_number` + audit log |
| `GET` | `/expenses` | `X-Business-ID` | `finance.view` | Daftar pengeluaran (`start_date`, `end_date`, `category_id`, `status`) |
| `GET` | `/expenses/{expense_id}` | `X-Business-ID` | `finance.view` | Detail pengeluaran |
| `PATCH` | `/expenses/{expense_id}` | `X-Business-ID` | `expense.update` | Ubah pengeluaran + audit log |
| `POST` | `/expenses/{expense_id}/void` | `X-Business-ID` | `expense.void` | Batalkan pengeluaran (`VOIDED`) + audit log |

### 2.9. Dashboard, Reports, & Audit Log
| Method | Endpoint | Header | Permission | Keterangan |
|---|---|---|---|---|
| `GET` | `/dashboard/summary` | `X-Business-ID` | `dashboard.view` | Ringkasan KPI periode & filter cabang |
| `GET` | `/reports/sales` | `X-Business-ID` | `report.view` | Laporan penjualan |
| `GET` | `/reports/income` | `X-Business-ID` | `report.view` | Laporan pemasukan manual |
| `GET` | `/reports/expenses` | `X-Business-ID` | `report.view` | Laporan pengeluaran |
| `GET` | `/reports/profit-loss` | `X-Business-ID` | `report.view` | Laporan laba rugi sederhana |
| `GET` | `/reports/products/performance` | `X-Business-ID` | `report.view` | Analitik performa produk & HPP |
| `GET` | `/reports/inventory/analytics` | `X-Business-ID` | `report.view` | Analitik nilai stok, low stock, & perputaran stok |
| `GET` | `/reports/purchases/analytics` | `X-Business-ID` | `report.view` | Analitik pembelian & performa supplier |
| `GET` | `/reports/customers/analytics` | `X-Business-ID` | `report.view` | Analitik pelanggan & kontribusi belanja |
| `GET` | `/reports/stores/comparison` | `X-Business-ID` | `report.view` | Perbandingan performa antar cabang |
| `GET` | `/reports/cashiers/performance` | `X-Business-ID` | `report.view` | Performa penjualan per kasir |
| `GET` | `/reports/cash-flow` | `X-Business-ID` | `report.view` | Laporan arus kas masuk & keluar |
| `GET` | `/reports/exports/{report_type}` | `X-Business-ID` | `report.view` | Export laporan ke CSV |
| `GET` | `/audit-logs` | `X-Business-ID` | `audit.view` | Daftar riwayat audit log bisnis |

### 2.10. Multi-Store & Stock Transfers
| Method | Endpoint | Header | Permission | Keterangan |
|---|---|---|---|---|
| `GET` | `/stores` | `X-Business-ID` | `store.view` | Daftar toko/cabang |
| `POST` | `/stores` | `X-Business-ID` | `store.manage` | Buat cabang baru |
| `GET` | `/stores/{store_id}` | `X-Business-ID` | `store.view` | Detail toko/cabang |
| `PATCH` / `PUT` | `/stores/{store_id}` | `X-Business-ID` | `store.manage` | Ubah informasi toko/cabang |
| `PATCH` | `/stores/{store_id}/status` | `X-Business-ID` | `store.manage` | Aktif/nonaktifkan cabang |
| `PATCH` | `/stores/{store_id}/main` | `X-Business-ID` | `store.manage` | Tetapkan toko utama bisnis |
| `GET` | `/stock-transfers` | `X-Business-ID` | `transfer.view` | Daftar transfer stok antar cabang |
| `POST` | `/stock-transfers` | `X-Business-ID` | `transfer.create` | Buat draft transfer stok |
| `GET` | `/stock-transfers/{transfer_id}` | `X-Business-ID` | `transfer.view` | Detail transfer stok |
| `POST` | `/stock-transfers/{transfer_id}/dispatch` | `X-Business-ID` | `transfer.manage` | Kirim stok (`STOCK_OUT` toko asal) |
| `POST` | `/stock-transfers/{transfer_id}/receive` | `X-Business-ID` | `transfer.manage` | Terima stok (`STOCK_IN` toko tujuan) |
| `POST` | `/stock-transfers/{transfer_id}/cancel` | `X-Business-ID` | `transfer.manage` | Batalkan transfer stok |

### 2.11. Customer & Supplier Management
| Method | Endpoint | Header | Permission | Keterangan |
|---|---|---|---|---|
| `GET` | `/pos/customers` | `X-Business-ID` | `pos.create` | Pencarian pelanggan aktif dari POS |
| `GET` | `/customers` | `X-Business-ID` | `customer.view` | Daftar pelanggan |
| `POST` | `/customers` | `X-Business-ID` | `customer.create` | Tambah pelanggan |
| `GET` | `/customers/{customer_id}` | `X-Business-ID` | `customer.view` | Detail pelanggan |
| `PUT` | `/customers/{customer_id}` | `X-Business-ID` | `customer.update` | Ubah data pelanggan |
| `PATCH` | `/customers/{customer_id}/status` | `X-Business-ID` | `customer.manage_status` | Aktif/nonaktifkan pelanggan |
| `GET` | `/customers/{customer_id}/sales` | `X-Business-ID` | `customer.view` | Riwayat transaksi pelanggan |
| `GET` | `/customers/{customer_id}/summary` | `X-Business-ID` | `customer.view` | Ringkasan belanja & poin pelanggan |
| `GET` | `/suppliers` | `X-Business-ID` | `supplier.view` | Daftar supplier |
| `POST` | `/suppliers` | `X-Business-ID` | `supplier.create` | Tambah supplier |
| `GET` | `/suppliers/{supplier_id}` | `X-Business-ID` | `supplier.view` | Detail supplier |
| `PUT` | `/suppliers/{supplier_id}` | `X-Business-ID` | `supplier.update` | Ubah data supplier |
| `PATCH` | `/suppliers/{supplier_id}/status` | `X-Business-ID` | `supplier.manage_status` | Aktif/nonaktifkan supplier |
| `GET` | `/suppliers/{supplier_id}/purchases` | `X-Business-ID` | `purchase.view` | Riwayat pembelian ke supplier |

### 2.12. Purchase Management
| Method | Endpoint | Header | Permission | Keterangan |
|---|---|---|---|---|
| `GET` | `/purchases` | `X-Business-ID` | `purchase.view` | Daftar transaksi pembelian |
| `POST` | `/purchases` | `X-Business-ID` | `purchase.create` | Buat transaksi pembelian (`PUR-YYYYMMDD-0001`) |
| `GET` | `/purchases/{purchase_id}` | `X-Business-ID` | `purchase.view` | Detail transaksi pembelian |
| `PUT` | `/purchases/{purchase_id}` | `X-Business-ID` | `purchase.update` | Ubah draft pembelian |
| `POST` | `/purchases/{purchase_id}/cancel` | `X-Business-ID` | `purchase.cancel` | Batalkan pembelian |
| `POST` | `/purchases/{purchase_id}/receive` | `X-Business-ID` | `purchase.receive` | Terima barang parsial/penuh (`STOCK_IN`) |
| `GET` | `/purchases/{purchase_id}/receipts` | `X-Business-ID` | `purchase.view` | Riwayat penerimaan barang |
| `GET` | `/purchases/{purchase_id}/payments` | `X-Business-ID` | `purchase.view` | Riwayat pembayaran ke supplier |
| `POST` | `/purchases/{purchase_id}/payments` | `X-Business-ID` | `purchase.pay` | Catat pembayaran ke supplier |

### 2.13. Cash Accounts, Budgets, & Receipts Upload
| Method | Endpoint | Header | Permission | Keterangan |
|---|---|---|---|---|
| `GET` | `/cash-accounts` | `X-Business-ID` | `account.view` | Daftar akun kas & rekening bank |
| `POST` | `/cash-accounts` | `X-Business-ID` | `account.manage` | Buat akun kas/bank |
| `POST` | `/cash-accounts/transfer` | `X-Business-ID` | `account.manage` | Mutasi/transfer saldo antar akun |
| `GET` | `/cash-accounts/{account_id}/mutations` | `X-Business-ID` | `account.view` | Riwayat mutasi saldo akun |
| `GET` | `/budgets` | `X-Business-ID` | `budget.view` | Daftar target omzet & anggaran cabang |
| `PUT` | `/budgets` | `X-Business-ID` | `budget.manage` | Simpan/ubah target omzet & anggaran cabang |
| `POST` | `/uploads/receipts` | `X-Business-ID` | `expense.create` | Upload bukti nota pengeluaran |
| `GET` | `/uploads/receipts/{filename}` | `X-Business-ID` | `finance.view` | Akses file bukti nota pengeluaran |

### 2.14. Cashier Shifts, Schedules, & Branch Staff
| Method | Endpoint | Header | Permission | Keterangan |
|---|---|---|---|---|
| `GET` | `/shifts/active` | `X-Business-ID` | `shift.manage` | Cek shift kasir yang sedang terbuka |
| `POST` | `/shifts/open` | `X-Business-ID` | `shift.manage` | Buka shift kasir dengan modal awal |
| `POST` | `/shifts/{shift_id}/close` | `X-Business-ID` | `shift.manage` | Tutup shift & rekonsiliasi laci kas |
| `GET` | `/shifts` | `X-Business-ID` | `shift.manage` | Riwayat shift kasir |
| `GET` | `/shifts/{shift_id}/cash-movements` | `X-Business-ID` | `shift.manage` | Daftar pergerakan kas laci (setoran ke owner, kas masuk/keluar) |
| `POST` | `/shifts/{shift_id}/cash-movements` | `X-Business-ID` | `shift.manage` | Catat setoran kas ke owner / pergerakan kas shift |
| `GET` | `/branch-staff` | `X-Business-ID` | `branch_staff.manage` | Daftar staf kasir di cabang |
| `PATCH` | `/branch-staff/{membership_id}/status` | `X-Business-ID` | `branch_staff.manage` | Aktif/nonaktifkan kasir cabang |
| `GET` | `/branch-schedules` | `X-Business-ID` | `branch_staff.manage` | Daftar jadwal shift kasir cabang |
| `POST` | `/branch-schedules` | `X-Business-ID` | `branch_staff.manage` | Buat jadwal shift kasir cabang |
| `PATCH` | `/branch-schedules/{schedule_id}/status` | `X-Business-ID` | `branch_staff.manage` | Ubah status jadwal shift kasir |

### 2.15. Promotions, Loyalty, Batches, & Consignment
| Method | Endpoint | Header | Permission | Keterangan |
|---|---|---|---|---|
| `GET` | `/promotions` | `X-Business-ID` | `promo.view` | Daftar promo, voucher, & harga paket |
| `POST` | `/promotions` | `X-Business-ID` | `promo.manage` | Buat promo/voucher (opsional per cabang & hari tertentu) |
| `PATCH` | `/promotions/{promo_id}/status` | `X-Business-ID` | `promo.manage` | Aktif/nonaktifkan promo |
| `POST` | `/pos/validate-promo` | `X-Business-ID` | `pos.create` | Validasi & hitung potongan promo di POS |
| `GET` | `/loyalty/settings` | `X-Business-ID` | `customer.view` | Ambil konfigurasi poin & tier loyalitas |
| `PUT` | `/loyalty/settings` | `X-Business-ID` | `loyalty.manage` | Ubah aturan poin & tier loyalitas |
| `GET` | `/loyalty/members` | `X-Business-ID` | `customer.view` | Daftar member loyalitas beserta poin & tier |
| `GET` | `/inventory/batches` | `X-Business-ID` | `batch.view` | Daftar batch & tanggal kedaluwarsa stok |
| `POST` | `/inventory/batches` | `X-Business-ID` | `batch.manage` | Catat batch & tanggal kedaluwarsa stok |
| `GET` | `/consignments` | `X-Business-ID` | `consignment.view` | Daftar barang konsinyasi |
| `POST` | `/consignments` | `X-Business-ID` | `consignment.manage` | Catat penerimaan barang konsinyasi |
| `POST` | `/consignments/{consignment_id}/settle` | `X-Business-ID` | `consignment.manage` | Settlement penjualan / retur barang konsinyasi |
