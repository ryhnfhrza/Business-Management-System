# BUSINESS RULES SPECIFICATION
# Business Management SaaS
### POS, Inventory, and Financial Management Platform

**Document Version:** 1.0  
**Status:** Final Baseline (MVP)  
**References:** [PRD.md](./PRD.md), [TDD.md](./TDD.md), [DATABASE_DESIGN.md](./DATABASE_DESIGN.md)

---

## 1. Tujuan Dokumen
Dokumen ini menjadi *single source of truth* untuk seluruh aturan bisnis, rumus perhitungan, validasi, dan batasan MVP yang wajib diterapkan di backend maupun frontend.

---

## 2. Multi-Tenancy & Isolasi Data
1. **Tenant Isolation:** Setiap data operasional (`stores`, `product_categories`, `products`, `inventories`, `stock_movements`, `sales`, `payments`, `payment_methods`, `income_categories`, `incomes`, `expense_categories`, `expenses`, `audit_logs`) terikat pada `business_id`.
2. **Validasi Konteks:** `business_id` diambil dari konteks request (`X-Business-ID` header) yang **wajib** divalidasi terhadap tabel `memberships` (status `ACTIVE`) untuk user yang sedang login.
3. **Larangan Cross-Business:** Relasi antar-entitas (misal `sale` dengan `product`, `product` dengan `category`, `sale` dengan `store`) wajib berasal dari `business_id` yang sama.
4. **Store MVP:** Setiap bisnis memiliki 1 toko utama (`stores.is_primary = TRUE`) yang dibuat otomatis saat registrasi bisnis. Pembatasan akses per toko (*store-level permission*) ditunda ke pasca-MVP.

---

## 3. Autentikasi, Session, & Onboarding Cashier
1. **Password Hashing:** Semua password wajib di-hash menggunakan **Argon2id**. Dilarang menyimpan plaintext atau menggunakan SHA-256 mandiri.
2. **Server-Side Session:** Login membuat session di tabel `sessions` (menyimpan `token_hash`, bukan token mentah) dan mengirim session ID via `HttpOnly` cookie (`Secure` pada production, `SameSite=Lax`).
3. **CSRF & CORS:** Request mutasi (`POST`, `PATCH`, `PUT`, `DELETE`) wajib divalidasi dengan CSRF token (`X-CSRF-Token`). CORS hanya mengizinkan origin `FRONTEND_URL` dengan `Access-Control-Allow-Credentials: true`.
4. **Session Lifecycle & Rate Limiting:** Session memiliki masa berlaku (`SESSION_TTL_HOURS`, default 24 jam). Logout mengisi `revoked_at` sehingga cookie tidak dapat digunakan kembali. Endpoint Login, Register, dan Change-Password dilindungi rate limiter (maksimal 5 percobaan gagal per 15 menit -> HTTP 429 `RATE_LIMIT_EXCEEDED`).
5. **Cashier Onboarding (MVP):**
   - Owner dapat membuat akun Cashier langsung melalui menu manajemen anggota dengan mengisi nama, email, dan password sementara (tanpa layanan email).
   - User baru tersebut dibuat dengan `users.must_change_password = TRUE`.
   - Saat login pertama kali, sistem wajib mengarahkan Cashier ke halaman ganti password dan menolak akses endpoint operasional bisnis hingga password diganti (`must_change_password = FALSE`).

---

## 4. Role-Based Access Control (RBAC)

Pada MVP, hanya terdapat 2 role bawaan: **`OWNER`** dan **`CASHIER`**. Role tambahan ditunda ke pasca-MVP.

| Permission Code | Deskripsi | OWNER | CASHIER |
|---|---|---:|---:|
| `dashboard.view` | Melihat ringkasan dashboard | Ya | Tidak |
| `business.view` | Melihat profil bisnis (untuk struk/header) | Ya | Ya |
| `business.manage` | Mengubah profil & pajak bisnis | Ya | Tidak |
| `store.view` | Melihat daftar/detail toko | Ya | Ya |
| `store.manage` | Mengelola toko | Ya | Tidak |
| `member.view` | Melihat daftar anggota bisnis | Ya | Tidak |
| `member.manage` | Menambah & menonaktifkan Cashier | Ya | Tidak |
| `product.view` | Melihat produk & kategori | Ya | Ya |
| `product.create` | Membuat produk & kategori | Ya | Tidak |
| `product.update` | Mengubah produk & kategori | Ya | Tidak |
| `product.delete` | Menonaktifkan produk & kategori | Ya | Tidak |
| `inventory.view` | Melihat stok & riwayat pergerakan | Ya | Ya (Terbatas di POS) |
| `inventory.stock_in` | Melakukan stock in | Ya | Tidak |
| `inventory.stock_out` | Melakukan stock out | Ya | Tidak |
| `inventory.adjust` | Melakukan stock adjustment | Ya | Tidak |
| `pos.create` | Melakukan transaksi POS & checkout | Ya | Ya |
| `transaction.view_own` | Melihat transaksi yang dibuat sendiri | Ya | Ya |
| `transaction.view_all` | Melihat seluruh transaksi bisnis | Ya | Tidak |
| `transaction.void` | Membatalkan transaksi (`VOIDED`) | Ya | Tidak |
| `finance.view` | Melihat ringkasan keuangan | Ya | Tidak |
| `income.create` | Mencatat pemasukan manual | Ya | Tidak |
| `income.update` | Mengubah pemasukan manual | Ya | Tidak |
| `income.void` | Membatalkan pemasukan manual | Ya | Tidak |
| `expense.create` | Mencatat pengeluaran | Ya | Tidak |
| `expense.update` | Mengubah pengeluaran | Ya | Tidak |
| `expense.void` | Membatalkan pengeluaran | Ya | Tidak |
| `report.view` | Melihat & mengekspor laporan | Ya | Tidak |
| `audit.view` | Melihat audit log | Ya | Tidak |

*Semua permission wajib diperiksa di backend.*

Selain `OWNER` dan `CASHIER`, sistem mendukung role operasional tambahan (`STORE_MANAGER`, `WAREHOUSE`, dan `FINANCE`) serta **custom permission override** per anggota melalui `membership_permission_overrides` sehingga hak akses dapat disesuaikan tanpa mengubah role bawaan.

---

## 5. Produk & Kategori
1. Harga modal (`purchase_price`) dan harga jual (`selling_price`) disimpan dalam **Rupiah penuh (`BIGINT`)** dan harus `>= 0`.
2. `minimum_stock` harus `>= 0`.
3. `sku` dan `barcode` bersifat opsional, tetapi jika diisi harus unik dalam satu `business_id`.
4. Produk menggunakan satu kolom `image_url` (opsional; pada Phase 3 divalidasi sebagai URL `http://`/`https://` eksternal; upload ke S3-compatible object storage ditunda hingga storage dikonfigurasi).
5. Produk atau kategori yang sudah dipakai tidak dihapus permanen; gunakan status `INACTIVE` (`DELETE /categories/{id}` langsung menonaktifkan kategori tanpa merusak referensi produk yang ada, dan kategori `INACTIVE` tidak dapat dipilih untuk produk baru). Produk `INACTIVE` tidak muncul di katalog POS.
6. **Inisialisasi Inventory:** Ketika produk baru dibuat, sistem wajib langsung membuat record `inventories` dengan `quantity = 0` untuk toko utama secara atomik dalam satu database transaction. Jika pembuatan inventory gagal, pembuatan produk juga harus dibatalkan.

---

## 6. Inventory & Stock Movement
1. **Stok Per Toko:** Stok disimpan di `inventories` unik per `(store_id, product_id)`.
2. **Larangan Stok Negatif:** Pada MVP, stok negatif dilarang mutlak (`quantity >= 0`). Checkout atau `stock_out` yang menghasilkan stok `< 0` wajib ditolak dengan error `INSUFFICIENT_STOCK`.
3. **Immutability:** Developer dilarang mengubah `inventories.quantity` tanpa mencatat baris baru di `stock_movements` dalam satu database transaction. `stock_movements` bersifat append-only.
4. **Enum `movement_type`:**
   - `STOCK_IN`: Penambahan stok manual.
   - `STOCK_OUT`: Pengurangan stok manual (rusak, hilang, pemakaian internal).
   - `SALE`: Pengurangan stok otomatis dari POS checkout.
   - `SALE_VOID`: Pengembalian stok dari item transaksi yang di-void dan dipilih untuk di-restock.
   - `ADJUSTMENT`: Penyesuaian selisih stok fisik (disimpan langsung di `stock_movements` dengan alasan pada kolom `notes`, tanpa tabel terpisah).
5. **Concurrency Control:** Setiap operasi mutasi stok wajib mengunci baris `inventories` dengan `SELECT ... FOR UPDATE` secara terurut berdasarkan `product_id` untuk mencegah *race condition* dan *deadlock*.
6. **Produk Nonaktif:** Produk berstatus `INACTIVE` tidak boleh menerima perubahan stok (`422 PRODUCT_INACTIVE`) dan tidak ditampilkan pada daftar *low stock*.
7. **Adjustment Tanpa Perubahan:** Jika `actual_quantity` sama dengan stok sistem saat ini, adjustment ditolak (`422 NO_STOCK_CHANGE`).

---

## 7. Perhitungan POS, Diskon, Pajak, & Pembulatan
1. **Aritmetika Akurat:** Seluruh perhitungan uang di backend dan frontend wajib menggunakan aritmetika desimal akurat (misal `shopspring/decimal` di Go). **Dilarang** menggunakan `float32`/`float64`.
2. **Aturan Pembulatan:** Menggunakan metode **Half-Up (`ROUND_HALF_UP`)** ke bilangan bulat Rupiah terdekat, diterapkan **per item** (untuk `quantity × selling_price`) dan pada perhitungan **pajak total transaksi** serta **diskon persentase**.
3. **Sifat Pajak:** Harga jual produk bersifat **tax-exclusive** (belum termasuk pajak). Default `businesses.tax_percentage` adalah `0.00%`.
4. **Rumus Checkout:**
   - `Gross Item = ROUND_HALF_UP(quantity × selling_price_snapshot)`
   - `Item Subtotal = Gross Item - item_discount_amount` (syarat: `0 <= item_discount_amount <= Gross Item`)
   - `Subtotal = SUM(Item Subtotal)`
   - `Transaction Discount`:
     - Jika nominal tetap: `discount_amount`
     - Jika persentase: `ROUND_HALF_UP(Subtotal × discount_percentage / 100)`
     - Syarat: `0 <= Transaction Discount <= Subtotal`
   - `Taxable Amount = Subtotal - Transaction Discount`
   - `Tax Amount = ROUND_HALF_UP(Taxable Amount × tax_percentage_snapshot / 100)`
   - `Grand Total = Taxable Amount + Tax Amount`
5. **Snapshot:** `sale_items` wajib menyimpan `product_name_snapshot`, `sku_snapshot`, `selling_price_snapshot`, `cost_price_snapshot`, dan `sales` wajib menyimpan `tax_percentage_snapshot`. Perubahan harga produk di masa depan tidak boleh mengubah data transaksi historis.
6. **Idempotency:** `POST /pos/checkout` wajib menyertakan `Idempotency-Key` unik per `business_id` untuk mencegah transaksi ganda.
7. **Penomoran Dokumen Harian:** Nomor transaksi (`TRX-YYYYMMDD-0001`), income (`INC-YYYYMMDD-0001`), dan expense (`EXP-YYYYMMDD-0001`) di-reset setiap hari berdasarkan timezone bisnis (`businesses.timezone`) menggunakan tabel `document_counters` secara atomik di dalam database transaction (dilarang menggunakan `COUNT(*) + 1`).

---

## 8. Pencatatan Pembayaran Manual (POS)
1. **Metode Pembayaran:** `CASH`, `BANK_TRANSFER`, `QRIS`, `DEBIT_CARD`, `E_WALLET`, `OTHER`.
2. **Manual Recording:** Pembayaran non-tunai hanya dicatat manual oleh kasir; sistem tidak memverifikasi mutasi bank/QRIS secara otomatis.
3. **Pembayaran Lunas:** Pada MVP, transaksi checkout **wajib dibayar lunas**:
   `SUM(payments.amount WHERE status = 'RECORDED') == sales.grand_total`.
4. **Split Payment:** Didukung di MVP; setiap metode disimpan sebagai baris terpisah di tabel `payments`.
5. **Tunai & Kembalian:** Khusus metode `CASH`, `cash_received >= amount` dan `change_amount = cash_received - amount` disimpan di tabel `payments`. Untuk non-tunai, `cash_received = NULL` dan `change_amount = 0`.
6. **Tidak Ada Kolom `total_paid` & `payment_status`:** `sales` tidak menyimpan `total_paid` maupun `payment_status`.

---

## 9. Void Transaction
1. Hanya user dengan permission `transaction.void` (`OWNER`) yang dapat melakukan void.
2. Transaksi berstatus `VOIDED` tidak dapat di-void ulang (`TRANSACTION_ALREADY_VOIDED`).
3. Alasan pembatalan (`void_reason`) **wajib** diisi.
4. **Keputusan Restock Per Item:** Saat melakukan void, pengguna memilih untuk setiap item apakah barang dikembalikan ke stok (`is_restocked = TRUE`) atau tidak (`is_restocked = FALSE`, misal barang rusak/terpakai).
   - Jika `is_restocked = TRUE`: stok `inventories` ditambah kembali dan dibuat `stock_movements` bertipe `SALE_VOID`.
   - Jika `is_restocked = FALSE`: stok `inventories` **tidak berubah** dan tidak ada `SALE_VOID` movement.
5. Status `sales` berubah menjadi `VOIDED`, seluruh `payments` terkait berubah menjadi `VOIDED`, dan tercatat di `audit_logs` (`SALE_VOIDED`).

---

## 10. Keuangan & Laporan Laba Rugi Sederhana
1. **Pemisahan Sales & Incomes:**
   - **Sales Revenue** dihitung langsung dari tabel `sales` (`WHERE status = 'COMPLETED'`).
   - **Jangan** membuat record otomatis di tabel `incomes` saat checkout.
   - Tabel `incomes` hanya menyimpan pemasukan manual (`source_type = 'MANUAL'`) dan memiliki `income_number` unik per business.
   - Tabel `expenses` memiliki `expense_number` unik per business.
2. **Pengecualian Void:** `sales` berstatus `VOIDED`, `incomes` berstatus `VOIDED`, dan `expenses` berstatus `VOIDED` **tidak dihitung** dalam laporan keuangan.
3. **Pemisahan Pembelian Stok vs Biaya Operasional:** Pembelian stok barang dagangan tidak dicatat sebagai *operating expense* pada laba rugi agar tidak terjadi penghitungan ganda dengan COGS/HPP.
4. **Rumus Keuangan (Periode Berdasarkan Timezone Bisnis):**
   - `Net Sales` (tidak termasuk pajak) = `SUM(sales.subtotal - sales.discount_amount)` (`status = 'COMPLETED'`)
   - `COGS (HPP)` = `SUM(ROUND_HALF_UP(sale_items.quantity × sale_items.cost_price_snapshot))` (dari `sales.status = 'COMPLETED'`)
   - `Gross Profit` = `Net Sales - COGS`
   - `Other Income` = `SUM(incomes.amount)` (`status = 'ACTIVE'`)
   - `Operating Expenses` = `SUM(expenses.amount)` (`status = 'ACTIVE'`)
   - `Net Profit` = `Gross Profit + Other Income - Operating Expenses`
   - `Total Income (Revenue)` = `Net Sales + Other Income`
   - `Profit Margin` = `(Net Profit / Total Income) × 100%` (jika `Total Income == 0`, kembalikan `0`)

---

## 11. Audit Log (MVP)
1. `audit_logs` bersifat *append-only* (tidak dapat diubah/dihapus).
2. Aktivitas minimal yang wajib dicatat pada MVP:
   - `SALE_VOIDED` (Void transaksi + keputusan restock)
   - `STOCK_ADJUSTED` (Stock adjustment)
   - `PRODUCT_CREATED`, `PRODUCT_UPDATED`, `PRODUCT_DEACTIVATED` (Perubahan produk penting, terutama harga)
   - `INCOME_CREATED`, `INCOME_UPDATED`, `INCOME_VOIDED`
   - `EXPENSE_CREATED`, `EXPENSE_UPDATED`, `EXPENSE_VOIDED`
   - `BUSINESS_UPDATED` (Perubahan profil & pajak bisnis)
   - `MEMBER_CREATED`, `MEMBER_UPDATED` (Pembuatan/penonaktifan Cashier)
3. Dilarang menyimpan password, session token, atau secret di dalam `old_value` / `new_value` audit log.

---

## 12. Multi-Store & Transfer Stok
1. Satu bisnis wajib memiliki tepat satu toko utama aktif (`is_main_store = true`).
2. `OWNER` memiliki akses ke seluruh cabang; anggota non-owner dibatasi pada cabang yang terdaftar di `user_store_access`.
3. Cabang yang dinonaktifkan tidak dapat menerima transaksi baru, tetapi data historisnya tetap dapat dilihat.
4. Transfer stok antar cabang (`TRF-YYYYMMDD-0001`):
   - `Dispatch` mengurangi stok toko asal (`STOCK_OUT`).
   - `Receive` menambah stok toko tujuan (`STOCK_IN`).
   - Pembatalan saat status `IN_TRANSIT` mengembalikan stok ke toko asal (`STOCK_IN`).

---

## 13. Pembelian (Purchase) & Penerimaan Barang
1. Pembelian menggunakan penomoran `PUR-YYYYMMDD-0001` dengan snapshot nama produk, SKU, satuan, dan harga beli per item.
2. Pembuatan transaksi pembelian (`DRAFT`) **tidak** langsung menambah stok.
3. Stok bertambah (`STOCK_IN`) hanya saat penerimaan barang (`receive`, baik parsial maupun penuh).
4. Pembayaran pembelian dicatat di `purchase_payments` dan tidak otomatis membuat entri `expenses` agar tidak terjadi pencatatan ganda pada laporan laba rugi.

---

## 14. Shift Kasir, Laci Kas & Akun Kas/Bank
1. Kasir membuka shift (`OPEN`) dengan modal awal (`opening_cash`) sebelum transaksi berjalan dan menutup shift (`CLOSED`) dengan rekonsiliasi uang fisik (`actual_cash`) terhadap `expected_cash`.
2. Setoran kas ke owner atau pergerakan kas laci dicatat di `shift_cash_movements` agar perhitungan `expected_cash` tetap akurat (tidak terbaca minus akibat kas sudah disetor).
3. Pemasukan, pengeluaran, dan mutasi antar akun kas/bank dapat terhubung ke `cash_accounts` dan tercatat dalam `account_mutations`.
4. Target omzet dan anggaran pengeluaran per cabang dicatat per bulan (`YYYY-MM`) pada `store_budgets`.

---

## 15. Promo, Voucher & Poin Loyalitas
1. Promo/voucher dapat berlaku untuk semua cabang (`store_id IS NULL`) atau khusus satu cabang tertentu (`store_id`), serta dapat dibatasi hari berlaku (`applicable_days`), masa berlaku, minimal belanja, dan kuota pemakaian.
2. Pengaturan poin dan tier loyalitas (`BRONZE`, `SILVER`, `GOLD`, `PLATINUM`) dikonfigurasi per bisnis di `loyalty_settings`; setiap perolehan atau penukaran poin dicatat di `customer_point_logs`.

---

## 16. Fitur Opsional Model Bisnis, Batch Kedaluwarsa & Konsinyasi
1. Setiap bisnis dapat mengatur profil `business_model` (mis. retail, kafe, klinik, toko bahan) serta mengaktifkan modul opsional `enable_consignment`, `enable_batch_expiry`, dan `auto_open_cash_drawer`.
2. Ketika pelacakan batch aktif, stok dengan tanggal kedaluwarsa dicatat pada `inventory_batches`.
3. Ketika konsinyasi aktif, barang titipan supplier dicatat di `consignments` & `consignment_items`, lalu diselesaikan melalui proses settlement penjualan atau retur ke supplier.
