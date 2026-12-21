# PRODUCT REQUIREMENTS DOCUMENT (PRD)
# Business Management SaaS
### Sistem Kasir (POS), Manajemen Stok, dan Keuangan untuk UMKM

**Versi:** 1.0  
**Status:** Draft – Acuan Pengembangan  
**Platform:** Web Application  
**Target Pengguna:** UMKM, toko retail, kedai, usaha makanan dan minuman, serta bisnis kecil lainnya.

---

# 1. Ringkasan Produk

## 1.1. Latar Belakang

Banyak pelaku UMKM masih menggunakan pencatatan manual atau aplikasi terpisah untuk mengelola penjualan, stok produk, pemasukan, dan pengeluaran bisnis.

Kondisi tersebut dapat menimbulkan beberapa masalah:

- Kesulitan mengetahui jumlah stok produk secara akurat.
- Kesulitan mencatat transaksi penjualan.
- Kesulitan mengetahui total pemasukan dan pengeluaran.
- Tidak mengetahui keuntungan bersih bisnis.
- Riwayat transaksi sulit ditelusuri.
- Pemilik usaha kesulitan memantau aktivitas karyawan.
- Data bisnis tersebar di beberapa tempat.

Untuk mengatasi masalah tersebut, dikembangkan sebuah aplikasi SaaS berbasis web yang menggabungkan sistem kasir (Point of Sale), manajemen inventaris, dan manajemen keuangan dalam satu platform.

## 1.2. Visi Produk

Membangun platform manajemen bisnis yang mudah digunakan, terjangkau, dan dapat membantu UMKM mengelola operasional serta kondisi keuangan bisnis dari satu aplikasi.

## 1.3. Tujuan Produk

1. Mempermudah pengguna dalam mengelola produk dan harga.
2. Mempermudah proses transaksi penjualan melalui sistem kasir.
3. Mengelola stok produk secara otomatis berdasarkan transaksi.
4. Mencatat pemasukan dan pengeluaran bisnis.
5. Menyediakan laporan penjualan dan keuangan.
6. Memungkinkan pemilik usaha memantau kinerja bisnis.
7. Mendukung banyak bisnis dan cabang dalam satu akun.
8. Menyediakan fondasi teknis untuk dikembangkan menjadi SaaS berbayar pada masa mendatang.

## 1.4. Prinsip Pengembangan

- Mudah digunakan oleh pemilik UMKM yang tidak memiliki pengetahuan teknis.
- Mengutamakan konsistensi data transaksi dan keuangan.
- Menggunakan arsitektur yang sederhana dan mudah dipelihara.
- Mengembangkan fitur berdasarkan prioritas.
- Tidak mengimplementasikan fitur kompleks sebelum kebutuhan dasarnya stabil.
- Setiap perubahan stok dan transaksi harus memiliki riwayat.
- Data setiap bisnis harus terisolasi.

---

# 2. Ruang Lingkup Produk

## 2.1. Fitur yang Termasuk dalam Versi 1.0

Versi pertama berfokus pada operasional dasar bisnis.

| Modul | Fitur |
|---|---|
| Authentication | Register, login, logout, profil |
| Business | Membuat dan mengelola bisnis |
| Store | Pengelolaan toko/cabang dasar |
| User Management | Mengundang dan mengelola anggota bisnis |
| Role & Permission | Hak akses Owner dan Cashier (MVP) |
| Product | CRUD produk, kategori, gambar, harga |
| Inventory | Stok, stok masuk, stok keluar, riwayat stok |
| POS | Keranjang, transaksi, checkout |
| Payment Recording | Pencatatan pembayaran manual |
| Transactions | Riwayat dan detail transaksi |
| Income | Pencatatan pemasukan |
| Expenses | Pencatatan pengeluaran |
| Finance | Ringkasan keuangan dan perhitungan laba |
| Dashboard | Ringkasan kondisi bisnis |
| Reports | Laporan penjualan, stok, pemasukan, pengeluaran |

## 2.2. Fitur yang Tidak Termasuk dalam Versi 1.0

Fitur berikut sengaja tidak dikembangkan pada tahap awal.

| Fitur | Status |
|---|---|
| Midtrans / Xendit | Tidak termasuk |
| Payment Gateway | Tidak termasuk |
| Verifikasi pembayaran otomatis | Tidak termasuk |
| Webhook pembayaran | Tidak termasuk |
| QRIS dinamis | Tidak termasuk |
| Pembayaran langganan SaaS | Tidak termasuk |
| Paket Free, Pro, Business | Ditunda |
| Auto-renewal subscription | Ditunda |
| Offline POS | Ditunda |
| Integrasi WhatsApp | Ditunda |
| Loyalty Point | Ditunda |
| Prediksi penjualan menggunakan AI | Ditunda |
| Akuntansi double-entry lengkap | Ditunda |
| Integrasi marketplace | Ditunda |
| Payroll | Ditunda |

**Catatan pembayaran:**

Aplikasi tetap harus memiliki fitur pencatatan metode pembayaran pelanggan, misalnya:

- Cash.
- Transfer Bank.
- QRIS.
- Debit Card.
- E-Wallet.
- Other.

Namun, seluruh pembayaran tersebut hanya dicatat berdasarkan informasi yang dimasukkan kasir. Aplikasi tidak memproses, memverifikasi, atau memastikan bahwa pembayaran benar-benar diterima.

Contoh: kasir memilih metode QRIS dan memasukkan nominal pembayaran. Aplikasi hanya menyimpan catatan pembayaran tersebut.

---

# 3. Target Pengguna dan Hak Akses

Aplikasi menggunakan konsep multi-tenant. Artinya, satu platform dapat digunakan oleh banyak bisnis, tetapi data masing-masing bisnis harus terpisah.

## 3.1. Jenis Pengguna

### A. Platform Super Admin *(Post-MVP / Phase 7)*

Pengelola platform SaaS. Fitur ini ditunda ke pasca-MVP.

Hak akses:
- Melihat daftar bisnis yang terdaftar.
- Melihat jumlah pengguna dan bisnis.
- Mengaktifkan atau menonaktifkan akun bisnis.
- Melihat status platform.
- Mengelola pengaturan global.
- Melihat log aktivitas administratif.

Super Admin tidak otomatis memiliki akses ke detail transaksi dan keuangan bisnis pelanggan.

### B. Business Owner *(MVP)*

Pemilik bisnis. Memiliki akses penuh terhadap bisnisnya.

Hak akses:
- Mengelola profil bisnis.
- Mengelola toko/cabang.
- Membuat dan mengelola akun Cashier/anggota bisnis.
- Mengelola role dan permission.
- Mengelola produk dan stok.
- Melakukan transaksi.
- Melihat seluruh laporan bisnis.
- Mengelola pemasukan dan pengeluaran.
- Melihat aktivitas karyawan dan audit log.

### C. Admin / Manager *(Post-MVP)*

Pengelola operasional bisnis. Role tambahan selain Owner dan Cashier ditunda ke pasca-MVP.

### D. Cashier *(MVP)*

Petugas kasir.

Hak akses:
- Melihat produk yang tersedia.
- Membuat transaksi penjualan.
- Mencatat pembayaran.
- Melihat transaksi yang dibuatnya.
- Mencetak atau melihat struk.

Cashier secara default tidak boleh:
- Menghapus transaksi yang sudah selesai.
- Mengubah harga produk utama.
- Mengubah stok secara langsung.
- Melihat seluruh laporan keuangan.
- Mengubah pengaturan bisnis.

## 3.2. Permission System

Gunakan Role-Based Access Control (RBAC). Pada MVP, role bawaan hanya **Owner** dan **Cashier**. Role tambahan ditunda ke pasca-MVP.

Daftar permission MVP:

| Permission | Owner | Cashier |
|---|---:|---:|
| dashboard.view | Ya | Tidak |
| business.view | Ya | Ya |
| business.manage | Ya | Tidak |
| store.view | Ya | Ya |
| store.manage | Ya | Tidak |
| member.view | Ya | Tidak |
| member.manage | Ya | Tidak |
| product.view | Ya | Ya |
| product.create | Ya | Tidak |
| product.update | Ya | Tidak |
| product.delete | Ya | Tidak |
| inventory.view | Ya | Ya (Terbatas di POS) |
| inventory.stock_in | Ya | Tidak |
| inventory.stock_out | Ya | Tidak |
| inventory.adjust | Ya | Tidak |
| pos.create | Ya | Ya |
| transaction.view_own | Ya | Ya |
| transaction.view_all | Ya | Tidak |
| transaction.void | Ya | Tidak |
| finance.view | Ya | Tidak |
| income.create | Ya | Tidak |
| income.update | Ya | Tidak |
| income.void | Ya | Tidak |
| expense.create | Ya | Tidak |
| expense.update | Ya | Tidak |
| expense.void | Ya | Tidak |
| report.view | Ya | Tidak |
| audit.view | Ya | Tidak |

Permission harus diperiksa di backend, bukan hanya menyembunyikan tombol di frontend.

---

# 4. Modul Authentication

## 4.1. Tujuan

Menyediakan sistem autentikasi agar pengguna dapat masuk dan mengakses bisnis sesuai hak aksesnya.

## 4.2. Fitur

### Register

Pengguna dapat membuat akun menggunakan:
- Nama lengkap.
- Email.
- Password.
- Konfirmasi password.

Aturan:
1. Email harus memiliki format valid.
2. Email tidak boleh sudah digunakan.
3. Password minimal 8 karakter, disimpan menggunakan hash Argon2id.
4. Setelah registrasi berhasil, pengguna diarahkan untuk membuat bisnis.

### Login

Input:
- Email.
- Password.

Proses:
1. Backend mencari pengguna berdasarkan email.
2. Backend memverifikasi password (Argon2id).
3. Backend membuat server-side session di database dan mengirim session ID melalui `HttpOnly` cookie (dengan `Secure` di production dan proteksi CSRF).
4. Jika pengguna memiliki flag `must_change_password` (misalnya Cashier yang baru dibuatkan akun oleh Owner), pengguna wajib mengganti password sebelum dapat menggunakan fitur operasional bisnis.
5. Pengguna mendapatkan akses sesuai membership dan role yang dimiliki.

### Logout

Pengguna dapat keluar dari aplikasi.

Jika menggunakan session atau refresh token, mekanisme logout harus mencabut session atau token yang bersangkutan.

### Profile

Pengguna dapat:
- Melihat profil.
- Mengubah nama.
- Mengubah foto profil.
- Mengubah password.

## 4.3. Acceptance Criteria

- Pengguna dapat melakukan registrasi.
- Email duplikat ditolak.
- Password tidak pernah disimpan sebagai teks biasa.
- Pengguna dapat login menggunakan akun valid.
- Password salah menghasilkan respons error.
- Pengguna yang belum login tidak dapat mengakses halaman privat.
- Pengguna yang sudah logout tidak dapat menggunakan session yang telah dicabut.

---

# 5. Modul Business Management

## 5.1. Tujuan

Mengelola identitas bisnis yang menggunakan aplikasi.

Satu pengguna dapat memiliki lebih dari satu bisnis. Satu bisnis juga dapat memiliki beberapa pengguna.

## 5.2. Membuat Bisnis

Data yang dibutuhkan:

| Field | Wajib | Keterangan |
|---|---|---|
| Business Name | Ya | Nama bisnis |
| Business Category | Ya | Kategori bisnis |
| Business Description | Tidak | Deskripsi |
| Phone | Tidak | Nomor telepon |
| Email | Tidak | Email bisnis |
| Address | Tidak | Alamat bisnis |
| Logo | Tidak | Logo bisnis |
| Currency | Ya | Default IDR |
| Tax Percentage | Tidak | Pajak jika digunakan |

Setelah bisnis berhasil dibuat:
- Pengguna pembuat otomatis menjadi Owner.
- Sistem membuat membership untuk pengguna tersebut.
- Sistem membuat toko utama.
- Sistem mengarahkan pengguna ke dashboard bisnis.

## 5.3. Pengelolaan Bisnis

Owner dapat:
- Melihat informasi bisnis.
- Mengubah informasi bisnis.
- Mengubah logo.
- Mengubah konfigurasi pajak.
- Mengubah pengaturan struk.
- Mengelola bisnis yang dimilikinya.

## 5.4. Business Switching

Jika pengguna memiliki beberapa bisnis, pengguna dapat berpindah bisnis melalui menu Business Switcher.

Setelah berpindah:
- Dashboard menampilkan data bisnis yang dipilih.
- Daftar produk hanya berasal dari bisnis tersebut.
- Transaksi hanya berasal dari bisnis tersebut.
- Laporan keuangan hanya berasal dari bisnis tersebut.

Backend wajib memvalidasi membership pengguna terhadap bisnis yang dipilih.

---

# 6. Modul Store / Branch Management

## 6.1. Tujuan

Memungkinkan satu bisnis memiliki satu atau lebih toko/cabang.

## 6.2. Fitur

- Membuat toko.
- Mengubah informasi toko.
- Menonaktifkan toko.
- Melihat daftar toko.
- Menentukan toko utama.
- Menentukan alamat toko.
- Menentukan jam operasional.

Data toko:
- Store Name.
- Store Code.
- Address.
- Phone.
- Business ID.
- Status.
- Created At.
- Updated At.

## 6.3. Aturan Bisnis

1. Setiap toko harus terhubung ke satu bisnis.
2. Setiap transaksi harus memiliki store_id.
3. Stok produk harus dapat dibedakan berdasarkan toko.
4. Pembatasan akses pengguna per toko (*store-level permission*) dan pengelolaan multi-toko lanjutan ditunda ke pasca-MVP. Pada MVP, setiap bisnis menggunakan satu toko utama yang dibuat otomatis saat bisnis didaftarkan.
5. Toko yang sudah memiliki transaksi tidak boleh dihapus permanen melalui operasi biasa. Gunakan status inactive.

Untuk versi awal, sistem dapat membuat satu toko otomatis ketika bisnis didaftarkan.

---

# 7. Modul Product Management

## 7.1. Tujuan

Mengelola semua produk yang dijual oleh bisnis.

## 7.2. Fitur Produk

Pengguna yang memiliki permission dapat:
- Menambahkan produk.
- Melihat daftar produk.
- Melihat detail produk.
- Mengubah produk.
- Menonaktifkan produk.
- Mengunggah gambar produk.
- Menghapus gambar produk.
- Mencari produk.
- Memfilter produk berdasarkan kategori.
- Mengurutkan produk.

## 7.3. Data Produk

| Field | Wajib | Keterangan |
|---|---|---|
| Name | Ya | Nama produk |
| SKU | Tidak | Kode produk |
| Barcode | Tidak | Barcode produk |
| Category ID | Tidak | Kategori |
| Description | Tidak | Deskripsi |
| Image URL | Tidak | Gambar produk |
| Purchase Price | Ya | Harga modal per unit |
| Selling Price | Ya | Harga jual per unit |
| Unit | Ya | pcs, kg, liter, box, dll. |
| Is Active | Ya | Status produk |

Ketentuan:
- Harga modal tidak boleh negatif.
- Harga jual tidak boleh negatif.
- Gambar bersifat opsional.
- SKU harus unik dalam lingkup bisnis jika diisi.
- Barcode harus unik dalam lingkup bisnis jika diisi.
- Produk nonaktif tidak dapat digunakan untuk transaksi baru.
- Produk yang pernah digunakan dalam transaksi tidak boleh dihapus permanen melalui operasi biasa.

## 7.4. Kategori Produk

Pengguna dapat:
- Membuat kategori.
- Mengubah kategori.
- Melihat kategori.
- Menonaktifkan kategori.

Contoh:
- Makanan.
- Minuman.
- Elektronik.
- Pakaian.
- Kosmetik.

Satu produk dapat memiliki satu kategori pada versi awal.

## 7.5. Upload Gambar

Ketentuan:
- Gambar tidak wajib.
- Format yang didukung: JPG, JPEG, PNG, dan WebP.
- Batas ukuran awal: 2 MB per gambar.
- Backend harus memvalidasi MIME type dan ukuran file.
- File disimpan di object storage.
- Database hanya menyimpan lokasi atau URL file.

## 7.6. Acceptance Criteria

- Produk dapat dibuat tanpa gambar.
- Produk dapat dibuat dengan gambar.
- Produk dapat diedit.
- Harga produk dapat diubah.
- Produk dapat dinonaktifkan.
- Produk tidak aktif tidak muncul dalam daftar produk POS.
- Produk milik bisnis A tidak dapat diakses oleh bisnis B.

---

# 8. Modul Inventory Management

## 8.1. Tujuan

Mengelola jumlah stok produk pada setiap toko.

## 8.2. Informasi Stok

Setiap stok produk harus memiliki:
- Product ID.
- Store ID.
- Current Stock.
- Minimum Stock.
- Updated At.

Stok harus dipisahkan berdasarkan toko.

## 8.3. Stock In

Digunakan ketika bisnis menerima atau menambahkan stok.

Input:
- Produk.
- Toko.
- Jumlah stok.
- Catatan.
- Tanggal.

Proses:
1. Validasi produk.
2. Validasi toko.
3. Validasi jumlah lebih besar dari nol.
4. Tambahkan stok.
5. Simpan stock movement dengan tipe IN.

## 8.4. Stock Out

Digunakan ketika stok keluar bukan karena penjualan.

Contoh:
- Produk rusak.
- Produk digunakan sendiri.
- Kehilangan stok.

Proses:
1. Pilih produk.
2. Masukkan jumlah.
3. Masukkan alasan.
4. Sistem memvalidasi stok tersedia.
5. Sistem mengurangi stok.
6. Sistem menyimpan riwayat stock movement.

Stok tidak boleh menjadi negatif.

## 8.5. Stock Adjustment

Digunakan ketika jumlah stok fisik berbeda dengan jumlah stok dalam aplikasi.

Contoh:
- Stok aplikasi: 20.
- Stok fisik: 18.
- Adjustment: -2.

Setiap adjustment wajib memiliki:
- Jumlah stok sebelumnya.
- Jumlah stok hasil penghitungan.
- Selisih.
- Alasan.
- Pengguna yang melakukan adjustment.
- Waktu perubahan.

## 8.6. Stock Movement

Semua perubahan stok harus tercatat.

Jenis movement:
- `STOCK_IN`: stok bertambah karena penambahan stok manual.
- `STOCK_OUT`: stok berkurang bukan karena penjualan (rusak, dipakai sendiri, hilang).
- `SALE`: stok berkurang karena transaksi penjualan.
- `SALE_VOID`: stok bertambah kembali karena item transaksi yang di-void dikembalikan ke persediaan.
- `ADJUSTMENT`: penyesuaian stok (selisih stok fisik dan aplikasi).

## 8.7. Low Stock

Jika current_stock kurang dari atau sama dengan minimum_stock, sistem menampilkan peringatan stok rendah.

Jika stok habis, sistem menampilkan status out of stock.

## 8.8. Aturan Penting

**Developer tidak boleh mengubah angka stok secara langsung tanpa mencatat stock movement.**

Perubahan stok dan pembuatan stock movement harus dilakukan dalam satu database transaction.

## 8.9. Acceptance Criteria

- Stok bertambah setelah stock in.
- Stok berkurang setelah stock out.
- Stok tidak dapat menjadi negatif.
- Setiap perubahan stok mempunyai riwayat.
- Penjualan otomatis mengurangi stok.
- Stok negatif dilarang mutlak pada MVP. Produk yang stoknya tidak mencukupi tidak dapat dijual dan checkout harus ditolak.
- Stok antar toko tidak tercampur.

---

# 9. Modul Point of Sale (POS)

## 9.1. Tujuan

Menyediakan halaman kasir untuk melakukan transaksi penjualan dengan cepat.

## 9.2. Tampilan POS

Halaman POS terdiri dari dua bagian utama.

**Bagian kiri: Product Catalog**
- Search produk.
- Filter kategori.
- Daftar produk.
- Gambar produk jika tersedia.
- Nama produk.
- Harga jual.
- Informasi stok.

**Bagian kanan: Shopping Cart**
- Daftar produk yang dipilih.
- Jumlah produk.
- Harga satuan.
- Subtotal item.
- Diskon.
- Pajak.
- Grand total.
- Tombol checkout.

## 9.3. Menambahkan Produk ke Keranjang

Ketika kasir memilih produk:
1. Sistem memeriksa produk aktif.
2. Sistem menambahkan produk ke keranjang.
3. Jika produk sudah ada di keranjang, quantity ditambah.
4. Sistem menghitung ulang subtotal.

Kasir dapat:
- Menambah quantity.
- Mengurangi quantity.
- Menghapus produk.
- Mengosongkan keranjang.

## 9.4. Perhitungan Transaksi

Harga produk bersifat **tax-exclusive** (belum termasuk pajak) dan default pajak bisnis adalah 0%. Diskon mendukung nominal tetap (Rupiah) dan persentase (%). Pembulatan nominal Rupiah menggunakan metode **Half-Up** per item (untuk perkalian `quantity × selling_price`) dan pada perhitungan pajak total transaksi.

Gunakan rumus:

Subtotal item:

`ROUND_HALF_UP(quantity × selling_price) - item_discount`

Subtotal transaksi:

`Total seluruh subtotal item`

Discount transaksi:

`Nominal diskon transaksi atau hasil pembulatan persentase diskon terhadap subtotal transaksi` (Total diskon tidak boleh melebihi subtotal)

Taxable Amount:

`Subtotal - Discount`

Tax Amount:

`ROUND_HALF_UP(Taxable Amount × tax_percentage / 100)`

Grand total:

`Taxable Amount + Tax Amount`

Aturan:
- Nilai transaksi tidak boleh negatif.
- Quantity harus lebih besar dari nol.
- Total diskon tidak boleh melebihi subtotal.
- Persentase pajak disimpan pada snapshot transaksi (`tax_percentage_snapshot`) agar laporan historis tetap akurat.
- Perhitungan final harus dilakukan atau diverifikasi di backend menggunakan aritmetika desimal akurat (dilarang menggunakan `float32`/`float64`).
- Backend tidak boleh mempercayai grand total dari frontend.

## 9.5. Checkout

Input checkout:
- Daftar produk.
- Quantity.
- Diskon jika ada.
- Metode pembayaran.
- Nominal pembayaran.
- Catatan opsional.

Proses:
1. Backend memvalidasi pengguna dan toko.
2. Backend memvalidasi seluruh produk.
3. Backend memeriksa stok terbaru.
4. Backend mengambil harga produk terbaru.
5. Backend menghitung ulang subtotal dan grand total.
6. Backend memvalidasi pembayaran.
7. Backend membuat transaksi.
8. Backend membuat transaction items.
9. Backend membuat payment records.
10. Backend mengurangi stok.
11. Backend membuat stock movement (`SALE`).
12. Seluruh proses disimpan dalam satu database transaction. (Pendapatan penjualan dihitung langsung dari tabel `sales`, tidak membuat record otomatis di tabel `incomes`).

Jika salah satu proses gagal, seluruh proses checkout harus dibatalkan.

## 9.6. Snapshot Data Produk

Setiap transaction item harus menyimpan:
- Product ID.
- Product Name.
- SKU.
- Quantity.
- Selling Price.
- Cost Price.
- Discount.
- Subtotal.

Mengapa?

Misalnya:
- Produk A awalnya dijual Rp10.000.
- Setelah satu bulan, harganya berubah menjadi Rp12.000.

Transaksi bulan sebelumnya harus tetap menunjukkan harga Rp10.000.

## 9.7. Status Transaksi

Status awal:
- COMPLETED.
- VOIDED.

Transaksi yang sudah selesai tidak boleh diedit sembarangan.

Jika transaksi perlu dibatalkan, gunakan proses void/refund sesuai permission dan aturan bisnis.

## 9.8. Acceptance Criteria

- Kasir dapat menambahkan produk ke keranjang.
- Quantity dapat diubah.
- Total dihitung dengan benar.
- Backend menghitung ulang total.
- Checkout berhasil mengurangi stok.
- Checkout gagal tidak boleh meninggalkan transaksi setengah jadi.
- Harga historis tetap tersimpan.
- Transaksi memiliki nomor unik.
- Transaksi tersimpan dengan identitas kasir dan toko.

---

# 10. Modul Payment Recording

## 10.1. Tujuan

Mencatat metode dan nominal pembayaran pelanggan ketika melakukan transaksi.

Modul ini bukan payment gateway.

## 10.2. Metode Pembayaran

Metode yang tersedia:
- CASH.
- BANK_TRANSFER.
- QRIS.
- DEBIT_CARD.
- E_WALLET.
- OTHER.

## 10.3. Informasi Pembayaran

Setiap payment record menyimpan:
- Transaction ID.
- Payment Method.
- Amount.
- Payment Status.
- Reference Number (opsional).
- Notes (opsional).
- Created By.
- Created At.

## 10.4. Pembayaran Tunai

Contoh:
- Total belanja: Rp75.000.
- Uang diterima: Rp100.000.
- Kembalian: Rp25.000.

Rumus:

`Change = Cash Received - Grand Total`

Syarat:
- Uang diterima minimal sebesar total transaksi.
- Kembalian tidak boleh negatif.

## 10.5. Pembayaran Non-Tunai

Contoh:
- Total belanja: Rp75.000.
- Metode: QRIS.
- Nominal dicatat: Rp75.000.

Sistem hanya menyimpan catatan bahwa kasir menerima pembayaran melalui QRIS.

Tidak ada proses:
- Membuat QRIS dinamis.
- Memverifikasi pembayaran otomatis.
- Memanggil API bank.
- Memproses pembayaran.
- Menerima webhook.

## 10.6. Split Payment

Versi 1.0 mendukung pembayaran dengan lebih dari satu metode.

Contoh:
- Total transaksi: Rp100.000.
- Cash: Rp40.000.
- QRIS: Rp60.000.

Validasi:

`Total seluruh payment amount = Grand Total`

Untuk pembayaran campuran, setiap metode pembayaran disimpan sebagai record terpisah.

## 10.7. Status Pembayaran

Pada MVP, transaksi checkout **wajib dibayar lunas** (`SUM(payment.amount) == grand_total`), termasuk jika menggunakan *split payment*. Pembayaran parsial (`PARTIAL`) atau utang/cicilan (`UNPAID`) belum didukung pada MVP, sehingga status payment record hanya `RECORDED` atau `VOIDED` (saat transaksi dibatalkan).

## 10.8. Acceptance Criteria

- Kasir dapat memilih metode pembayaran.
- Pembayaran tunai dapat menghitung kembalian.
- Pembayaran non-tunai dapat dicatat manual.
- Split payment dapat dilakukan.
- Total pembayaran harus sama dengan grand total saat checkout.
- Data pembayaran dapat dilihat pada detail transaksi.
- Tidak ada integrasi payment gateway.

---

# 11. Modul Transaction Management

## 11.1. Tujuan

Menyimpan dan mengelola riwayat transaksi penjualan.

## 11.2. Daftar Transaksi

Informasi yang ditampilkan:
- Transaction Number.
- Date.
- Cashier.
- Store.
- Total Items.
- Grand Total.
- Payment Status.
- Transaction Status.

Fitur:
- Search nomor transaksi.
- Filter tanggal.
- Filter kasir.
- Filter metode pembayaran.
- Filter status.
- Pagination.

## 11.3. Detail Transaksi

Menampilkan:
- Nomor transaksi.
- Tanggal.
- Nama bisnis.
- Nama toko.
- Kasir.
- Daftar produk.
- Quantity.
- Harga satuan.
- Diskon.
- Pajak.
- Total.
- Metode pembayaran.
- Nominal pembayaran.
- Kembalian.
- Catatan.

## 11.4. Void Transaction

Hanya pengguna dengan permission tertentu yang dapat membatalkan transaksi.

Proses:
1. Pengguna memilih transaksi.
2. Pengguna memasukkan alasan pembatalan (wajib) dan menentukan keputusan *restock* per item (apakah masing-masing item dikembalikan ke stok atau tidak).
3. Backend memeriksa permission (`transaction.void`).
4. Backend memastikan transaksi belum dibatalkan (`COMPLETED`).
5. Backend mengubah status transaksi menjadi `VOIDED` dan membatalkan record pembayaran terkait (`VOIDED`).
6. Untuk setiap item yang dipilih untuk di-restock, backend mengembalikan stok ke `inventories` dan membuat `stock_movements` bertipe `SALE_VOID`. Item yang tidak dipilih untuk di-restock tidak menambah stok.
7. Transaksi `VOIDED` otomatis dikecualikan dari perhitungan laporan penjualan dan laba rugi.
8. Backend menyimpan audit log (`SALE_VOIDED`).

Void harus dilakukan secara atomik.

Transaksi yang sudah dibatalkan tidak boleh dibatalkan kembali.

## 11.5. Acceptance Criteria

- Riwayat transaksi dapat ditampilkan.
- Detail transaksi dapat dilihat.
- Pengguna hanya dapat melihat data sesuai hak akses.
- Transaksi selesai tidak dapat dihapus permanen melalui operasi biasa.
- Pembatalan transaksi harus memiliki alasan.
- Stok dan pencatatan keuangan disesuaikan secara konsisten.

---

# 12. Modul Income Management

## 12.1. Tujuan

Mencatat pemasukan bisnis, baik yang berasal dari penjualan maupun pemasukan lainnya.

## 12.2. Sumber Pemasukan

1. **Sales Revenue:** dihitung langsung dari tabel `sales` yang berstatus `COMPLETED` (bukan dicatat ulang ke tabel `incomes`).
2. **Other Income:** pemasukan manual selain penjualan (dicatat di tabel `incomes` dengan `source_type = MANUAL`).

Contoh Other Income:
- Pendapatan jasa.
- Pendapatan sewa.
- Pendapatan tambahan.
- Pendapatan lainnya.

## 12.3. Fitur

- Menambahkan pemasukan manual.
- Melihat daftar pemasukan.
- Melihat detail pemasukan.
- Mengubah pemasukan manual.
- Membatalkan pemasukan manual.
- Memfilter berdasarkan tanggal dan kategori.

## 12.4. Data Income

- Income Number.
- Business ID.
- Store ID (opsional).
- Category.
- Amount.
- Description.
- Date.
- Source Type.
- Reference ID.
- Created By.

## 12.5. Aturan Bisnis

- Pendapatan penjualan dihitung langsung dari tabel `sales`, bukan dibuat sebagai record di tabel `incomes`.
- Modul Income hanya digunakan untuk mencatat pemasukan manual selain penjualan (`MANUAL`).
- Jika transaksi penjualan dibatalkan (`VOIDED`), laporan penjualan otomatis mengecualikan transaksi tersebut.
- Pemasukan manual harus memiliki kategori dan nomor unik (`income_number`).
- Perubahan atau pembatalan pemasukan manual harus dicatat dalam audit log.

---

# 13. Modul Expense Management

## 13.1. Tujuan

Mencatat semua pengeluaran operasional bisnis.

## 13.2. Contoh Kategori Pengeluaran

- Pembelian bahan baku.
- Gaji karyawan.
- Listrik.
- Internet.
- Sewa tempat.
- Transportasi.
- Marketing.
- Perawatan.
- Peralatan.
- Pengeluaran lainnya.

## 13.3. Fitur

- Menambahkan pengeluaran.
- Mengubah pengeluaran.
- Melihat daftar pengeluaran.
- Melihat detail pengeluaran.
- Membatalkan pengeluaran.
- Mengelola kategori.
- Upload bukti pengeluaran.
- Filter berdasarkan tanggal dan kategori.

## 13.4. Data Expense

- Expense Number.
- Business ID.
- Store ID.
- Category ID.
- Amount.
- Description.
- Expense Date.
- Payment Method.
- Attachment URL.
- Created By.
- Status.

## 13.5. Aturan Bisnis

- Amount harus lebih besar dari nol.
- Kategori wajib dipilih.
- Pengeluaran harus memiliki tanggal.
- Bukti pengeluaran bersifat opsional.
- Pengeluaran yang dibatalkan tidak dihitung dalam laporan.
- Setiap perubahan harus memiliki audit log.

**Catatan penting:** Pembelian stok barang untuk dijual kembali tidak boleh otomatis dianggap sebagai biaya operasional pada perhitungan laba rugi. Pembelian stok harus dipisahkan dari biaya operasional agar tidak terjadi penghitungan ganda dengan HPP/COGS.

---

# 14. Modul Financial Overview

## 14.1. Tujuan

Memberikan gambaran sederhana mengenai kondisi keuangan bisnis.

Versi pertama berfokus pada laporan manajemen sederhana, bukan sistem akuntansi lengkap.

## 14.2. Informasi Keuangan

Dashboard keuangan menampilkan:

- Total Sales.
- Total Income.
- Total Expenses.
- Cost of Goods Sold (COGS).
- Gross Profit.
- Net Profit.
- Profit Margin.

## 14.3. Definisi Perhitungan

### Total Sales (Net Sales)

Jumlah penjualan bersih (tidak termasuk pajak) dari transaksi berstatus `COMPLETED` dalam periode tertentu: `SUM(subtotal - discount_amount)`.

### Other Income

Jumlah pemasukan manual (`incomes` berstatus `ACTIVE`) selain penjualan.

### COGS / HPP

Harga modal produk yang terjual dari transaksi berstatus `COMPLETED`.

Rumus:

`COGS = Sum(Quantity × Snapshot Cost Price)`

### Gross Profit

`Gross Profit = Net Sales - COGS`

### Total Expenses

Jumlah biaya operasional yang valid (`expenses` berstatus `ACTIVE`) dalam periode tertentu.

### Net Profit

Untuk laporan manajemen sederhana:

`Net Profit = Gross Profit + Other Income - Operating Expenses`

### Profit Margin

`Profit Margin = (Net Profit / (Net Sales + Other Income)) × 100%`

Jika `(Net Sales + Other Income)` bernilai nol, margin ditampilkan sebagai 0, bukan membagi dengan nol.

## 14.4. Aturan Periode

Pengguna dapat memilih:
- Hari ini.
- Kemarin.
- 7 hari terakhir.
- 30 hari terakhir.
- Bulan ini.
- Bulan sebelumnya.
- Rentang tanggal khusus.

Gunakan zona waktu bisnis saat menentukan awal dan akhir hari.

## 14.5. Catatan Akurasi

Laporan keuangan versi awal adalah laporan manajemen berdasarkan transaksi yang dicatat di aplikasi.

Laporan ini belum tentu sama dengan saldo aktual rekening bank atau kas fisik karena aplikasi belum memiliki rekonsiliasi rekening dan integrasi pembayaran.

Jangan menyebut angka penjualan sebagai uang yang sudah diterima jika pembayaran belum diverifikasi secara independen.

---

# 15. Modul Dashboard

## 15.1. Tujuan

Memberikan ringkasan operasional dan keuangan bisnis.

## 15.2. Komponen Dashboard

### Ringkasan

- Total Sales.
- Total Transactions.
- Total Income.
- Total Expenses.
- Gross Profit.
- Net Profit.

### Grafik

- Grafik penjualan harian.
- Grafik pemasukan dan pengeluaran.
- Grafik penjualan berdasarkan periode.

### Informasi Tambahan

- Produk terlaris.
- Produk dengan stok rendah.
- Produk habis.
- Transaksi terbaru.
- Aktivitas terbaru.

## 15.3. Filter

Dashboard dapat difilter berdasarkan:
- Periode.
- Toko/cabang, jika pengguna memiliki akses.

## 15.4. Acceptance Criteria

- Data dashboard berasal dari database.
- Filter periode memengaruhi seluruh komponen yang relevan.
- Data hanya berasal dari bisnis aktif.
- Dashboard tidak menampilkan data bisnis lain.
- Angka ringkasan sesuai dengan laporan pada periode yang sama.

---

# 16. Modul Reports

## 16.1. Tujuan

Menyediakan laporan untuk membantu pemilik bisnis mengevaluasi performa usaha.

## 16.2. Laporan Penjualan

Informasi:
- Nomor transaksi.
- Tanggal.
- Kasir.
- Jumlah item.
- Total transaksi.
- Metode pembayaran.
- Status transaksi.

## 16.3. Laporan Produk

Informasi:
- Nama produk.
- Quantity terjual.
- Total penjualan.
- HPP.
- Estimasi keuntungan kotor.

## 16.4. Laporan Stok

Informasi:
- Nama produk.
- Stok saat ini.
- Minimum stok.
- Riwayat stok masuk.
- Riwayat stok keluar.
- Penyesuaian stok.

## 16.5. Laporan Keuangan

- Laporan pemasukan.
- Laporan pengeluaran.
- Laporan laba rugi sederhana.
- Ringkasan penjualan.
- Ringkasan HPP.

## 16.6. Export

Versi awal dapat menyediakan:
- CSV.
- Excel.
- PDF.

Jika implementasi export memperlambat MVP, prioritaskan CSV terlebih dahulu.

---

# 17. Modul Customer Management

## 17.1. Tujuan

Menyimpan informasi pelanggan dan menghubungkannya dengan transaksi.

## 17.2. Fitur

- Membuat pelanggan.
- Melihat daftar pelanggan.
- Mengubah pelanggan.
- Melihat detail pelanggan.
- Melihat riwayat transaksi pelanggan.

## 17.3. Data Pelanggan

- Name.
- Phone.
- Email.
- Address.
- Notes.

Pelanggan bersifat opsional ketika melakukan transaksi.

Sediakan pelanggan umum seperti "Pelanggan Umum" untuk transaksi tanpa identitas pelanggan.

---

# 18. Modul Supplier dan Purchase Management

## 18.1. Tujuan

Mencatat supplier dan pembelian stok bisnis.

## 18.2. Supplier

Fitur:
- Menambahkan supplier.
- Mengubah supplier.
- Melihat supplier.
- Melihat riwayat pembelian.

Data:
- Name.
- Phone.
- Email.
- Address.
- Notes.

## 18.3. Purchase

Fitur:
- Membuat pembelian stok.
- Memilih supplier.
- Menambahkan produk.
- Menentukan quantity.
- Menentukan harga beli.
- Mencatat pembayaran pembelian.
- Melihat riwayat pembelian.

## 18.4. Alur Pembelian

1. Pengguna membuat catatan pembelian.
2. Pengguna memilih supplier.
3. Pengguna menambahkan produk dan jumlah.
4. Sistem menghitung total pembelian.
5. Pengguna mengonfirmasi barang diterima.
6. Sistem menambahkan stok.
7. Sistem membuat stock movement IN.
8. Sistem menyimpan riwayat pembelian.

## 18.5. Batasan Versi 1.0

Jika fitur purchase belum masuk MVP, stok tetap dapat ditambahkan menggunakan Stock In.

Modul purchase dapat dikembangkan setelah POS dan inventaris stabil.

Pembelian stok harus dibedakan dari pengeluaran operasional. Jika pencatatan pembayaran pembelian sudah diterapkan, jangan menghitung pembelian stok sekaligus sebagai biaya operasional dan HPP.

---

# 19. Modul Employee Management

## 19.1. Tujuan

Mengelola anggota yang bekerja dalam bisnis.

## 19.2. Fitur (MVP Onboarding)

Pada MVP, modul Employee Management lengkap (absensi, shift) ditunda, namun Owner dapat melakukan onboarding Cashier/anggota bisnis:
- Membuat akun Cashier langsung dengan mengisi nama, email, dan password sementara (tanpa memerlukan layanan email).
- Melihat daftar anggota.
- Menonaktifkan akses anggota.

## 19.3. Aturan

- Password sementara disimpan menggunakan hash Argon2id.
- Cashier yang dibuatkan akun wajib mengganti password ketika pertama kali login (`must_change_password`).
- Pengguna harus menjadi anggota bisnis sebelum dapat mengakses data bisnis.
- Pada MVP, setiap anggota memiliki role `Owner` atau `Cashier`.
- Owner tidak dapat kehilangan akses kepemilikan tanpa proses khusus.
- Pengguna yang dinonaktifkan tidak dapat melakukan aktivitas baru dalam bisnis tersebut.

Pembatasan akses per toko, absensi, dan shift kerja ditunda ke pasca-MVP.

---

# 20. Modul Notification

## 20.1. Tujuan

Memberikan informasi mengenai kondisi penting dalam bisnis.

## 20.2. Notifikasi Versi Awal

- Stok produk menipis.
- Stok produk habis.
- Transaksi berhasil.
- Pengeluaran berhasil dicatat.
- Anggota baru bergabung.

## 20.3. Kanal

Versi awal cukup menggunakan in-app notification.

Email, WhatsApp, dan push notification dapat ditambahkan pada tahap berikutnya.

---

# 21. Modul Audit Log

## 21.1. Tujuan

Merekam aktivitas penting agar perubahan data dapat ditelusuri.

## 21.2. Aktivitas yang Dicatat

- Login dan logout.
- Pembuatan bisnis.
- Perubahan pengaturan bisnis.
- Pembuatan dan perubahan produk.
- Stock adjustment.
- Void transaksi.
- Pencatatan pengeluaran.
- Perubahan role dan permission.
- Aktivitas administratif Super Admin.

## 21.3. Informasi Audit Log

- User ID.
- Business ID.
- Action.
- Entity Type.
- Entity ID.
- Old Value (jika relevan).
- New Value (jika relevan).
- IP Address (jika tersedia).
- Created At.

Audit log tidak boleh dapat diubah oleh pengguna biasa.

---

# 22. Modul SaaS Platform Administration

## 22.1. Tujuan

Menyediakan fitur untuk pengelola platform.

## 22.2. Fitur

- Melihat daftar bisnis.
- Melihat jumlah pengguna.
- Melihat status bisnis.
- Mengaktifkan bisnis.
- Menonaktifkan bisnis.
- Melihat statistik penggunaan platform.
- Mengelola pengumuman platform.
- Melihat audit log administratif.

## 22.3. Batasan

- Tidak ada subscription checkout.
- Tidak ada payment gateway.
- Tidak ada penagihan otomatis.
- Tidak ada pembatasan fitur berdasarkan paket langganan.
- Tidak ada akses otomatis ke transaksi dan laporan keuangan pelanggan.

Fitur ini dapat dikembangkan setelah fitur operasional bisnis stabil.

---

# 23. Arsitektur dan Teknologi

## 23.1. Stack Teknologi yang Direkomendasikan

| Bagian | Teknologi |
|---|---|
| Backend | Golang |
| Frontend | React + TypeScript |
| Database | MySQL 8.x (InnoDB) |
| Cache | Redis (opsional pada MVP) |
| API | REST API |
| API Documentation | OpenAPI 3.x |
| CSS | Tailwind CSS |
| UI Components | shadcn/ui |
| Icons | Lucide |
| Charts | Recharts |
| Container | Docker |
| Image Storage | S3-compatible object storage |
| Background Job | Ditambahkan jika diperlukan |

MySQL 8.x dengan storage engine InnoDB adalah pilihan database utama yang digunakan secara konsisten di seluruh dokumen teknis dan skema database.

## 23.2. Backend Architecture

Gunakan Modular Monolith.

Jangan langsung memecah aplikasi menjadi banyak microservices.

Setiap modul memiliki tanggung jawab masing-masing.

Contoh:

- Auth Module.
- Business Module.
- Store Module.
- Product Module.
- Inventory Module.
- POS Module.
- Payment Recording Module.
- Transaction Module.
- Finance Module.
- Report Module.
- Employee Module.

Setiap modul dapat menggunakan struktur:

- Handler: menerima HTTP request dan mengirim response.
- Service: menjalankan business logic.
- Repository: berkomunikasi dengan database.
- Model: struktur data internal.
- DTO: struktur request dan response.

## 23.3. Frontend Architecture

Gunakan React + TypeScript.

Pisahkan berdasarkan fitur:

- Authentication.
- Dashboard.
- Business.
- Products.
- Inventory.
- POS.
- Transactions.
- Finance.
- Reports.
- Settings.

Frontend tidak boleh menjadi sumber kebenaran perhitungan transaksi, stok, maupun permission.

Backend tetap menjadi sumber kebenaran.

---

# 24. Aturan Multi-Tenancy dan Keamanan

Bagian ini wajib diterapkan sejak awal karena aplikasi merupakan SaaS.

## 24.1. Tenant Isolation

Setiap data bisnis harus memiliki identitas bisnis yang sesuai.

Contoh:
- Products.
- Stores.
- Transactions.
- Expenses.
- Incomes.
- Inventory.

Backend harus memastikan pengguna hanya dapat mengakses data bisnis tempat ia menjadi anggota.

Jangan mempercayai business_id yang dikirim frontend tanpa validasi.

## 24.2. Authentication

- Password menggunakan Argon2id atau bcrypt.
- Token/session harus dikelola secara aman.
- Endpoint privat harus memerlukan autentikasi.
- Logout harus menangani pencabutan session sesuai mekanisme autentikasi.

## 24.3. Authorization

Setiap endpoint yang membutuhkan permission harus melakukan pemeriksaan di backend.

Contoh:
- Cashier tidak boleh mengubah harga produk.
- Cashier tidak boleh melakukan stock adjustment.
- Admin tidak boleh mengakses bisnis yang bukan kewenangannya.

## 24.4. Input Validation

Validasi:
- Email.
- Nominal uang.
- Quantity.
- ID produk.
- ID bisnis.
- ID toko.
- File upload.
- Tanggal.

## 24.5. Database Safety

- Gunakan parameterized queries.
- Gunakan database transaction untuk operasi yang saling bergantung.
- Hindari penghapusan permanen data transaksi.
- Simpan waktu dengan format konsisten.
- Gunakan audit log untuk aktivitas penting.

---

# 25. Database Domain dan Entitas Utama

Daftar ini merupakan panduan entitas untuk desain database. Developer harus menentukan tipe data, foreign key, unique constraint, index, dan relasi final ketika menyusun database schema.

## 25.1. Authentication dan Tenant

- users
- sessions
- tenants
- memberships
- roles
- permissions
- role_permissions
- membership_roles

## 25.2. Business dan Store

- businesses
- stores

## 25.3. Product dan Inventory

- products (termasuk `image_url` untuk gambar produk di MVP)
- product_categories
- inventories
- stock_movements (mencakup `ADJUSTMENT` dengan catatan alasan)

## 25.4. POS dan Transaction

- sales
- sale_items
- payments
- payment_methods

## 25.5. Finance

- incomes
- income_categories
- expenses
- expense_categories

## 25.6. Customer dan Supplier

- customers
- suppliers
- purchases
- purchase_items

## 25.7. Employee dan System

- employees (opsional jika data karyawan dipisahkan dari membership)
- notifications
- audit_logs

## 25.8. Relasi Utama

1. Satu user dapat memiliki banyak membership.
2. Satu business memiliki banyak membership.
3. Satu business memiliki banyak store.
4. Satu business memiliki banyak product.
5. Satu product dapat memiliki satu kategori.
6. Satu store memiliki banyak inventory.
7. Satu product dapat memiliki inventory pada banyak store.
8. Satu store memiliki banyak sales.
9. Satu sale memiliki banyak sale_items.
10. Satu sale dapat memiliki satu atau lebih payments.
11. Satu business memiliki banyak income dan expenses.
12. Satu supplier dapat memiliki banyak purchase.
13. Satu purchase memiliki banyak purchase_items.

## 25.9. Ketentuan Database

- Gunakan primary key yang konsisten.
- Gunakan foreign key untuk menjaga integritas relasi.
- Gunakan `BIGINT` untuk nominal uang Rupiah penuh, bukan floating point (`FLOAT`/`DOUBLE`).
- Gunakan index pada kolom yang sering dicari dan difilter.
- Gunakan unique constraint untuk kombinasi data yang harus unik.
- Gunakan soft delete atau status inactive untuk data yang masih memiliki relasi historis.
- Semua tabel bisnis harus memiliki mekanisme isolasi tenant.
- Semua tabel transaksi harus menyimpan waktu pembuatan.
- Gunakan database migration untuk perubahan schema.

---

# 26. Aturan Bisnis Kritis

Aturan berikut tidak boleh dilanggar ketika implementasi.

## 26.1. Transaction Consistency

Checkout harus bersifat atomik.

Pembuatan sale, sale_items, payments, pengurangan inventory, stock movement, dan pencatatan keuangan terkait harus berhasil bersama-sama atau gagal bersama-sama.

## 26.2. Stock Consistency

Jangan mengubah stok secara langsung tanpa stock movement.

## 26.3. Price Snapshot

Perubahan harga produk tidak boleh mengubah harga transaksi lama.

## 26.4. Cost Snapshot

Perubahan harga modal produk tidak boleh mengubah HPP transaksi lama.

## 26.5. Tenant Isolation

Tidak boleh ada pengguna yang mengakses data bisnis lain hanya dengan mengganti ID pada URL atau request body.

## 26.6. Permission Validation

Semua permission harus diperiksa backend.

## 26.7. Payment Recording

Pembayaran non-tunai hanya merupakan pencatatan manual, bukan bukti verifikasi dari penyedia pembayaran.

## 26.8. Financial Consistency

- Penjualan yang dibatalkan tidak boleh tetap dihitung sebagai penjualan bersih.
- HPP berasal dari snapshot cost price pada item transaksi.
- Pembelian stok tidak boleh dihitung sebagai biaya operasional sekaligus HPP.
- Pemasukan dari penjualan tidak boleh dihitung dua kali.
- Pengeluaran yang dibatalkan tidak dihitung dalam laporan.

## 26.9. Concurrency

Jika dua kasir mencoba menjual stok terakhir secara bersamaan, backend harus memastikan hanya transaksi yang valid yang berhasil.

Gunakan mekanisme seperti row-level locking atau conditional stock update dalam database transaction.

---

# 27. User Flow Utama

## 27.1. Registrasi Bisnis

1. Pengguna membuka halaman register.
2. Pengguna mengisi nama, email, dan password.
3. Sistem membuat akun.
4. Pengguna diarahkan ke halaman pembuatan bisnis.
5. Pengguna mengisi informasi bisnis.
6. Sistem membuat bisnis.
7. Sistem membuat membership dengan role Owner.
8. Sistem membuat toko utama.
9. Pengguna diarahkan ke dashboard.

## 27.2. Menambahkan Produk

1. Pengguna membuka menu Products.
2. Pengguna menekan tombol Add Product.
3. Pengguna mengisi nama produk.
4. Pengguna memilih kategori.
5. Pengguna memasukkan harga modal.
6. Pengguna memasukkan harga jual.
7. Pengguna mengunggah gambar jika tersedia.
8. Pengguna menyimpan produk.
9. Backend memvalidasi data.
10. Produk tersimpan.
11. Produk muncul dalam daftar produk.

Stok awal dapat dimasukkan melalui proses Stock In.

## 27.3. Transaksi Penjualan

1. Kasir membuka POS.
2. Kasir memilih produk.
3. Produk masuk ke keranjang.
4. Kasir mengatur quantity.
5. Sistem menghitung subtotal.
6. Kasir melanjutkan checkout.
7. Sistem menampilkan total transaksi.
8. Kasir memilih metode pembayaran.
9. Kasir memasukkan nominal pembayaran.
10. Backend memvalidasi transaksi dan stok.
11. Sistem menyimpan transaksi.
12. Sistem mengurangi stok.
13. Sistem mencatat pembayaran.
14. Sistem menampilkan struk.

## 27.4. Mencatat Pengeluaran

1. Pengguna membuka menu Expenses.
2. Pengguna memilih Add Expense.
3. Pengguna memilih kategori.
4. Pengguna memasukkan nominal.
5. Pengguna memasukkan deskripsi.
6. Pengguna memilih tanggal.
7. Pengguna mengunggah bukti jika tersedia.
8. Pengguna menyimpan.
9. Backend memvalidasi data.
10. Pengeluaran tersimpan.
11. Dashboard keuangan diperbarui.

---

# 28. UI/UX Requirements

## 28.1. Layout

Gunakan layout dashboard dengan:

- Sidebar navigation.
- Top navigation.
- Business switcher.
- User profile menu.
- Main content area.

## 28.2. Sidebar

Menu utama:

**Overview**
- Dashboard.

**Sales**
- POS.
- Transactions.

**Catalog**
- Products.
- Categories.
- Inventory.
- Stock Movements.

**Finance**
- Overview.
- Income.
- Expenses.
- Financial Reports.

**Business**
- Customers.
- Suppliers.
- Purchases.
- Employees.

**Settings**
- Business Settings.
- Store Management.
- User Management.
- Roles & Permissions.

Menu yang tidak tersedia untuk suatu role harus disembunyikan dari navigasi, tetapi backend tetap wajib memeriksa permission.

## 28.3. Design Guidelines

- Desain modern dan profesional.
- Tampilan sederhana dan mudah dipahami.
- Responsive desktop, tablet, dan mobile.
- Gunakan warna yang konsisten.
- Gunakan tabel untuk data administratif.
- Gunakan card untuk ringkasan.
- Gunakan modal atau halaman form untuk input.
- Gunakan toast untuk notifikasi.
- Tampilkan loading, empty state, dan error state.
- Berikan konfirmasi untuk aksi berisiko.
- Gunakan format mata uang Rupiah.

## 28.4. POS UX

POS harus mengutamakan kecepatan transaksi.

- Search produk harus mudah ditemukan.
- Produk dapat dipilih dengan cepat.
- Keranjang selalu terlihat pada layar besar.
- Checkout harus memiliki alur sederhana.
- Total pembayaran harus terlihat jelas.
- Tombol konfirmasi harus mudah ditemukan.
- Tampilkan informasi stok jika relevan.

---

# 29. Non-Functional Requirements

## 29.1. Performance

- Halaman utama harus dapat dimuat dengan cepat pada koneksi internet yang wajar.
- Endpoint daftar data harus mendukung pagination.
- Query database harus menggunakan index yang sesuai.
- Dashboard tidak boleh melakukan query yang tidak perlu.
- Hindari N+1 query.
- Upload gambar harus menggunakan object storage, bukan menyimpan binary gambar besar langsung di tabel transaksi atau produk.

## 29.2. Reliability

- Operasi transaksi harus konsisten.
- Kegagalan checkout tidak boleh mengurangi stok sebagian.
- Error harus dicatat melalui logging.
- Aplikasi harus memiliki health check.
- Database harus memiliki backup berkala sebelum digunakan untuk produksi.

## 29.3. Security

- Authentication dan authorization wajib diterapkan.
- Tenant isolation wajib diterapkan.
- Password wajib di-hash.
- Upload file harus divalidasi.
- Endpoint sensitif harus memiliki rate limiting sesuai kebutuhan.
- Data penting tidak boleh diekspos melalui response API yang tidak diperlukan.

## 29.4. Maintainability

- Kode harus modular.
- Business logic tidak boleh diletakkan seluruhnya di handler.
- Gunakan migration.
- Gunakan environment variables untuk konfigurasi.
- Gunakan struktur response dan error yang konsisten.
- Setiap modul penting harus memiliki unit test.
- Dokumentasikan endpoint menggunakan OpenAPI.

---

# 30. Testing Requirements

## 30.1. Authentication Testing

- Register dengan data valid.
- Register dengan email duplikat.
- Login dengan password benar.
- Login dengan password salah.
- Akses endpoint tanpa autentikasi.
- Logout dan penggunaan kembali session yang dicabut.

## 30.2. Product Testing

- Membuat produk valid.
- Membuat produk tanpa gambar.
- Membuat produk dengan gambar.
- Mengubah harga.
- Menggunakan SKU duplikat.
- Mengakses produk bisnis lain.

## 30.3. Inventory Testing

- Stock in.
- Stock out.
- Stock adjustment.
- Stok tidak mencukupi.
- Stok negatif.
- Dua transaksi bersamaan pada stok terakhir.

## 30.4. POS Testing

- Transaksi satu produk.
- Transaksi banyak produk.
- Mengubah quantity.
- Diskon.
- Pajak.
- Pembayaran tunai.
- Pembayaran non-tunai.
- Split payment.
- Stok tidak mencukupi.
- Checkout gagal.
- Checkout berulang akibat request duplikat.

## 30.5. Finance Testing

- Menambahkan pemasukan manual.
- Menambahkan pengeluaran.
- Membatalkan pengeluaran.
- Menghitung HPP.
- Menghitung laba kotor.
- Menghitung laba bersih.
- Memastikan transaksi batal tidak masuk dalam penjualan bersih.

## 30.6. Security Testing

- Pengguna bisnis A mengakses data bisnis B.
- Cashier mencoba mengakses fitur Owner.
- Pengguna tanpa login mengakses endpoint privat.
- Pengguna mengirim ID toko yang bukan kewenangannya.
- Pengguna mengirim nominal transaksi yang dimanipulasi.

---

# 31. Development Roadmap

Pengembangan dilakukan bertahap. Jangan membangun seluruh modul sekaligus.

## Phase 1 — Foundation

Tujuan: Membuat fondasi aplikasi dan multi-tenancy.

Fitur:
- Project setup.
- Database setup.
- Authentication.
- User profile.
- Business registration.
- Business management.
- Membership.
- Store management.
- Basic RBAC.
- Tenant isolation.

Output:
Pengguna dapat mendaftar, membuat bisnis, dan masuk ke dashboard bisnis.

## Phase 2 — Product dan Inventory

Fitur:
- Product CRUD.
- Category CRUD.
- Product image upload.
- Stock in.
- Stock out.
- Stock adjustment.
- Stock movement.
- Low stock indicator.

Output:
Pengguna dapat mengelola produk dan stok.

## Phase 3 — POS dan Transaction

Fitur:
- POS interface.
- Product search.
- Cart.
- Checkout.
- Manual payment recording.
- Cash change calculation.
- Split payment.
- Transaction history.
- Transaction detail.
- Receipt.
- Void transaction.

Output:
Kasir dapat melakukan transaksi penjualan dan stok diperbarui secara otomatis.

## Phase 4 — Financial Management

Fitur:
- Income.
- Expense.
- Income category.
- Expense category.
- HPP.
- Gross profit.
- Net profit.
- Financial overview.

Output:
Pemilik bisnis dapat melihat pemasukan, pengeluaran, dan estimasi keuntungan.

## Phase 5 — Dashboard dan Reports

Fitur:
- Dashboard.
- Sales report.
- Product report.
- Inventory report.
- Income report.
- Expense report.
- Financial report.
- Date filters.
- CSV export.

Output:
Pemilik bisnis dapat memantau performa usaha.

## Phase 6 — Business Operations

Fitur:
- Customer management.
- Supplier management.
- Purchase management.
- Employee management.
- Store-level permissions.
- Multi-store stock.
- Audit log.
- In-app notifications.

Output:
Aplikasi dapat mendukung operasional bisnis yang lebih lengkap.

## Phase 7 — SaaS Platform Management

Fitur:
- Super Admin.
- Business management.
- Platform statistics.
- Business activation/deactivation.
- Platform audit logs.

Output:
Platform dapat dikelola oleh administrator SaaS.

## Phase 8 — Advanced Features

Fitur:
- Subscription plans.
- Subscription billing.
- Payment gateway.
- WhatsApp integration.
- Offline POS.
- Advanced accounting.
- Loyalty program.
- AI business assistant.

Output:
Pengembangan produk menuju SaaS komersial yang lebih matang.

---

# 32. MVP Definition

MVP adalah versi produk yang dapat digunakan untuk menjalankan aktivitas bisnis dasar.

MVP wajib memiliki:

1. Register dan login.
2. Membuat bisnis.
3. Business isolation.
4. Satu toko utama.
5. Role Owner dan Cashier.
6. Product CRUD.
7. Category CRUD.
8. Upload gambar produk opsional.
9. Stock management.
10. POS.
11. Checkout.
12. Manual payment recording.
13. Transaction history.
14. Transaction detail.
15. Income recording.
16. Expense recording.
17. Perhitungan HPP.
18. Laporan laba rugi sederhana.
19. Dashboard.
20. Basic sales report.
21. Audit log untuk aktivitas penting (void transaction, stock adjustment, perubahan produk penting, perubahan income, perubahan expense, dan perubahan pengaturan bisnis).
22. Onboarding Cashier oleh Owner (dengan wajib ganti password saat login pertama).

Fitur seperti supplier, purchase order, multi-store, subscription, dan payment gateway bukan syarat MVP.

**MVP dinyatakan selesai ketika satu bisnis dapat mendaftar, membuat produk, memasukkan stok, melakukan transaksi penjualan, mencatat pembayaran, dan melihat laporan keuangannya tanpa mencampur data bisnis lain.**

---

# 33. Definition of Done

Sebuah fitur dianggap selesai jika:

1. Fitur berjalan sesuai requirement.
2. Backend memiliki validasi.
3. Permission diperiksa di backend.
4. Tenant isolation sudah diuji.
5. Error handling tersedia.
6. Database migration tersedia jika ada perubahan schema.
7. API memiliki dokumentasi.
8. Frontend dapat menggunakan API.
9. Loading dan error state tersedia.
10. Test untuk business logic penting sudah dibuat.
11. Tidak ada perubahan data parsial pada operasi yang harus atomik.
12. Fitur telah diuji menggunakan skenario normal dan skenario gagal.

---

# 34. Panduan Implementasi untuk Developer Junior dan AI Coding Assistant

Bagian ini menjadi aturan kerja selama pengembangan.

## 34.1. Jangan Mengembangkan Semua Fitur Sekaligus

Kerjakan satu phase secara berurutan.

Contoh:

- Selesaikan Authentication terlebih dahulu.
- Setelah selesai, implementasikan Business Management.
- Setelah selesai, implementasikan Membership dan RBAC.
- Lanjutkan ke Product Management.
- Lanjutkan ke Inventory.
- Setelah fondasi tersebut stabil, baru implementasikan POS.

Jangan langsung meminta AI membuat seluruh aplikasi dalam satu prompt.

## 34.2. Satu Task Harus Memiliki Batas yang Jelas

Contoh task yang benar:

"Implementasikan fitur Create Product pada backend Golang. Gunakan handler-service-repository pattern. Produk harus terhubung dengan business_id dan category_id. Validasi nama, harga modal, dan harga jual. Pastikan pengguna hanya dapat membuat produk pada bisnis tempat ia menjadi anggota. Sertakan migration, unit test service, dan dokumentasi endpoint."

Contoh task yang kurang baik:

"Buatkan seluruh backend aplikasi kasir."

## 34.3. Aturan Implementasi Backend

- Gunakan struktur modular.
- Pisahkan handler, service, dan repository.
- Handler hanya mengurus HTTP request dan response.
- Service berisi business logic.
- Repository mengurus database.
- Gunakan DTO untuk request dan response.
- Gunakan database transaction untuk operasi penting.
- Gunakan error handling yang konsisten.
- Jangan membuat query database di dalam handler.
- Jangan mengandalkan validasi frontend.
- Jangan mengimplementasikan fitur yang belum masuk scope.

## 34.4. Aturan Implementasi Frontend

- Gunakan TypeScript.
- Pisahkan halaman berdasarkan modul.
- Gunakan komponen yang dapat digunakan kembali.
- Gunakan API client terpusat.
- Tangani loading, error, dan empty state.
- Jangan menghitung nilai transaksi sebagai sumber kebenaran.
- Jangan menyimpan permission hanya sebagai state frontend.
- Jangan membuat mock data sebagai data produksi.

## 34.5. Aturan untuk AI Coding Assistant

Setiap kali memberikan task kepada AI:

1. Berikan konteks produk.
2. Berikan phase yang sedang dikerjakan.
3. Berikan modul yang sedang dibuat.
4. Berikan requirement yang relevan.
5. Jelaskan file atau bagian yang boleh diubah.
6. Minta AI memeriksa struktur kode yang sudah ada sebelum membuat file.
7. Minta AI tidak mengubah modul lain tanpa alasan.
8. Minta AI menjelaskan perubahan yang dilakukan.
9. Minta AI menjalankan atau menyarankan test yang relevan.
10. Periksa hasil implementasi sebelum melanjutkan ke task berikutnya.

Jika AI tidak memahami requirement, AI harus bertanya atau menyebutkan asumsi. AI tidak boleh mengarang business logic.

## 34.6. Aturan Perubahan Requirement

Jika ada fitur baru:
- Tentukan tujuan fitur.
- Tentukan pengguna yang dapat mengaksesnya.
- Tentukan dampak ke database.
- Tentukan dampak ke API.
- Tentukan dampak ke modul lain.
- Tentukan test yang diperlukan.

Jangan langsung menambahkan fitur tanpa mengevaluasi dampaknya terhadap transaksi, stok, dan laporan keuangan.

---

# 35. Kesimpulan Produk

Business Management SaaS merupakan aplikasi web yang menggabungkan sistem kasir, manajemen produk, inventaris, dan keuangan dalam satu platform.

Fokus versi awal adalah menyelesaikan kebutuhan operasional UMKM terlebih dahulu:

- Mengelola produk.
- Mengelola stok.
- Melakukan transaksi.
- Mencatat pembayaran manual.
- Mengelola pemasukan.
- Mengelola pengeluaran.
- Mengetahui estimasi keuntungan bisnis.

Aplikasi dirancang dengan fondasi multi-tenant sehingga dapat dikembangkan menjadi SaaS yang digunakan banyak bisnis.

Fitur payment gateway, subscription billing, dan integrasi eksternal lainnya akan ditambahkan setelah fungsi inti aplikasi stabil.

**Prinsip utama: bangun sistem kasir dan manajemen bisnis yang benar-benar berfungsi terlebih dahulu. Setelah itu, kembangkan menjadi platform SaaS komersial secara bertahap.**