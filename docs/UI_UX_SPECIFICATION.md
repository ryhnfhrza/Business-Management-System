# UI/UX SPECIFICATION (MVP)
# Business Management SaaS
### POS, Inventory, and Financial Management Platform

**Document Version:** 1.0  
**Tech Stack:** React + TypeScript + Tailwind CSS + shadcn/ui + Lucide + Recharts  
**References:** [PRD.md](./PRD.md), [TDD.md](./TDD.md), [BUSINESS_RULES.md](./BUSINESS_RULES.md)

---

## 1. Tujuan Dokumen
Menjadi panduan struktur halaman, navigasi, komponen, dan interaksi antarmuka bagi developer frontend agar tampilan konsisten, cepat digunakan di kasir, serta mematuhi aturan validasi dan RBAC.

---

## 2. Layout & Navigasi

### 2.1. App Shell
- **Sidebar Navigation** (kiri, collapsible pada layar kecil).
- **Topbar Navigation**: Business Switcher (hanya menampilkan bisnis milik user), indikator toko aktif, nama & role user, dan User Profile Menu (Profil, Ganti Password, Logout).
- **Main Content Area**: Area konten utama dengan dukungan *loading skeleton*, *empty state*, dan *error state* yang jelas.

### 2.2. Struktur Menu Sidebar Berdasarkan Role (MVP)

| Grup | Menu | Route | OWNER | CASHIER |
|---|---|---|---|---|
| **Overview** | Dashboard | `/app/dashboard` | Ya | Tidak (redirect ke `/app/pos`) |
| **Sales** | POS (Kasir) | `/app/pos` | Ya | Ya |
| **Sales** | Transactions | `/app/transactions` | Ya (semua) | Ya (hanya milik sendiri) |
| **Catalog** | Products | `/app/products` | Ya | Ya (Read-Only) |
| **Catalog** | Categories | `/app/categories` | Ya | Ya (Read-Only) |
| **Catalog** | Inventory | `/app/inventory` | Ya | Tidak (hanya via POS) |
| **Catalog** | Stock Movements | `/app/inventory/movements` | Ya | Tidak |
| **Finance** | Finance Overview | `/app/finance` | Ya | Tidak |
| **Finance** | Manual Incomes | `/app/finance/incomes` | Ya | Tidak |
| **Finance** | Expenses | `/app/finance/expenses` | Ya | Tidak |
| **Reports** | Reports | `/app/reports` | Ya | Tidak |
| **Settings** | Business & Store | `/app/settings/business` | Ya | Tidak |
| **Settings** | Members (Cashier) | `/app/settings/members` | Ya | Tidak |
| **Settings** | Audit Logs | `/app/settings/audit-logs` | Ya | Tidak |

*Menu yang tidak sesuai role disembunyikan di frontend, namun backend tetap memvalidasi permission.*

---

## 3. Alur Halaman Khusus

### 3.1. Auth & Onboarding Flow
- `/login` & `/register`: Halaman `/register` melakukan pendaftaran Owner + Bisnis + Toko Utama dalam satu langkah atomik, lalu mengarahkan user ke `/app/dashboard`.
- **First-Login Cashier (`must_change_password = true`):** Setelah login, jika `must_change_password` bernilai `true`, user otomatis diarahkan ke `/change-password` dan tidak dapat membuka `/app/*` sebelum mengganti password sementara.

### 3.2. Layar POS (`/app/pos`)
Dioptimalkan untuk kecepatan transaksi:
- **Kolom Kiri (Product Catalog):**
  - Search bar (nama / SKU / barcode).
  - Filter kategori (tabs/pills).
  - Grid kartu produk: gambar (fallback placeholder jika `image_url` kosong), nama, harga jual (format `Rp`), dan badge stok (`Tersedia`, `Stok Rendah`, `Habis`).
  - Produk dengan stok `0` tidak dapat ditambahkan ke keranjang (disabled).
- **Kolom Kanan (Shopping Cart):**
  - Daftar item di keranjang (Zustand state): nama, qty (`+/-` atau input desimal sesuai satuan), harga satuan, subtotal item (pembulatan Half-Up).
  - Input diskon item / diskon transaksi (toggle `Rp` atau `%`, validasi tidak melebihi subtotal).
  - Ringkasan: Subtotal, Diskon, Pajak (`tax_percentage` bisnis), Grand Total (menonjol).
  - Tombol **Checkout** membuka **Checkout & Payment Modal**.
- **Checkout & Payment Modal:**
  - Mendukung 1 metode pembayaran atau **Split Payment** (tambah baris metode: `CASH`, `BANK_TRANSFER`, `QRIS`, `DEBIT_CARD`, `E_WALLET`, `OTHER`).
  - Untuk `CASH`: input *Uang Diterima* (`cash_received`), tampilkan *Kembalian* otomatis (`cash_received - amount`).
  - Untuk non-tunai: input nominal + `reference_number` opsional (dengan catatan bahwa ini pencatatan manual).
  - Tombol konfirmasi disabled jika total alokasi pembayaran `!= Grand Total`, dan mengirimkan `Idempotency-Key` unik per upaya checkout.
  - Setelah sukses: tampilkan **Receipt / Struk** (siap cetak via `window.print()`).

### 3.3. Detail & Void Transaction (`/app/transactions/:id`)
- Menampilkan nomor transaksi, kasir, toko, item snapshot, rincian diskon/pajak, daftar pembayaran, dan tombol cetak struk.
- Tombol **Void Transaction** (khusus `OWNER` pada transaksi `COMPLETED`): membuka modal yang mewajibkan **alasan pembatalan** dan **checkbox restock per item** ("Kembalikan ke stok?" untuk tiap item).

---

## 4. Standar Format & UX
- **Mata Uang:** Format Rupiah Indonesia (`Rp10.000`, tanpa desimal sen).
- **Tanggal & Waktu:** Konversi dari UTC API ke timezone bisnis (`Asia/Jakarta`) di UI.
- **Konfirmasi Aksi Berisiko:** Wajib menampilkan dialog konfirmasi sebelum menonaktifkan produk/member, melakukan *stock adjustment*, atau *void* transaksi/income/expense.
- **Feedback:** Gunakan toast notification untuk sukses/gagal mutasi data.
