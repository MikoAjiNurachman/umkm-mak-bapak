# UMKM ERP - Warung Digital

Aplikasi kasir dan manajemen warung sederhana.

## Cara Menjalankan

### Windows

1. **Klik 2x** file `umkm-erp.exe`
2. Tunggu sampai muncul tulisan "Server running on :8080"
3. Buka browser (Chrome/Edge)
4. Ketik di address bar: `http://localhost:8080`
5. Login dengan:
   - **Email:** admin@warung.com
   - **Password:** password

### Mac

1. **Klik 2x** file `umkm-erp-mac` (atau `umkm-erp-mac-arm` untuk Mac M1/M2)
2. Kalau muncul warning "cannot be opened", buka System Preferences → Security & Privacy → klik "Open Anyway"
3. Tunggu sampai muncul tulisan "Server running on :8080"
4. Buka browser (Chrome/Safari)
5. Ketik di address bar: `http://localhost:8080`
6. Login dengan:
   - **Email:** admin@warung.com
   - **Password:** password

## Fitur

- ✅ **Kasir (POS)** - Jualan cepat dengan kategori produk
- ✅ **Produk** - Kelola menu makanan, minuman, snack
- ✅ **Stok** - Otomatis berkurang saat jualan
- ✅ **Laporan** - Penjualan harian, mingguan, bulanan
- ✅ **Analisis** - COGS, BEP, ROI

## Menu

| Menu | Fungsi |
|------|--------|
| **Dashboard** | Ringkasan penjualan hari ini |
| **Kasir (POS)** | Jualan dan transaksi |
| **Produk** | Tambah/edit menu dan stok |
| **Transaksi** | Riwayat semua penjualan |
| **Laporan** | Grafik dan analisis bisnis |

## Tips

- **Jangan tutup window hitam** (command prompt) selama pakai aplikasi
- **Backup data** cukup copy file `umkm-erp.db` ke USB/cloud
- **Ganti password** di menu Produk → Admin

## Troubleshooting

### Port sudah dipakai
Buat file `.env` di folder yang sama dengan exe:
```
PORT=3000
```
Lalu akses `http://localhost:3000`

### Database error
Hapus file `umkm-erp.db`, lalu jalankan ulang (data akan hilang).

### Lupa password
Hubungi yang install aplikasi ini.

## Support

Kalau ada masalah, screenshot errornya dan kirim ke yang install aplikasi.
