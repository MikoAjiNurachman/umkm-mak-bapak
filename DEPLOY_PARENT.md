# 🚀 Panduan Install di Laptop Ortu (Single Executable)

## Ringkasan

Hasil akhir: **1 file .exe** yang tinggal klik 2x, gak perlu install Node.js, Go, atau apapun.

## Quick Start (Untuk Kamu - Developer)

### 1. Build Frontend
```bash
cd frontend
npm install
npm run build
```

### 2. Copy ke Backend
```bash
mkdir -p backend/embed/static
cp -r frontend/dist/* backend/embed/static/
```

### 3. Build Executable
```bash
cd backend

# Windows (dari Mac/Linux)
GOOS=windows GOARCH=amd64 go build -o umkm-erp.exe -ldflags="-s -w" main_embed.go seed.go

# Mac Intel
GOOS=darwin GOARCH=amd64 go build -o umkm-erp-mac -ldflags="-s -w" main_embed.go seed.go

# Mac M1/M2
GOOS=darwin GOARCH=arm64 go build -o umkm-erp-mac-arm -ldflags="-s -w" main_embed.go seed.go
```

Atau pakai script otomatis:
```bash
./build.sh windows    # atau mac, mac-arm, linux
```

## File untuk Ortu

Kirim/copy ke laptop ortu:
```
C:\UMKM-ERP\
├── umkm-erp.exe          ← Tinggal klik 2x
└── README_USER.md        ← Panduan singkat
```

## Cara Pakai Ortu

1. **Klik 2x** `umkm-erp.exe`
2. Tunggu window hitam muncul tulisan "Server running"
3. Buka browser → ketik `http://localhost:8080`
4. Login: `admin@warung.com` / `password`

## Shortcut (Opsional)

Buat shortcut di Desktop:
1. Right-click `umkm-erp.exe` → Send to → Desktop
2. Rename jadi "Warung Digital"
3. Ortu tinggal klik icon di desktop

## Auto-Start (Opsional)

Kalau mau auto-start saat Windows nyala:
1. `Win + R` → ketik `shell:startup` → Enter
2. Copy shortcut `umkm-erp.exe` ke folder yang terbuka

## Yang Terjadi di Belakang

- `umkm-erp.exe` = Backend Go + Frontend Next.js (sudah di-embed)
- Database SQLite tersimpan di `umkm-erp.db` (auto-create)
- Port 8080 untuk akses web

## Keunggulan

✅ **Single file** - cuma 1 exe (~15-20MB)
✅ **No install** - gak perlu Node.js, Go, atau runtime lain
✅ **Portable** - bisa pindah folder, tetap jalan
✅ **Database lokal** - SQLite, gak perlu server database
✅ **Auto-seed** - data sample otomatis dibuat pertama kali

## Troubleshooting Ortu

| Masalah | Solusi |
|---------|--------|
| Window hitam tertutup | Klik 2x lagi, jangan tutup window |
| Port 8080 dipakai | Buat file `.env` dengan `PORT=3000` |
| Database error | Hapus file `umkm-erp.db`, restart |
| Antivirus block | Add exception atau klik "Run anyway" |

## Update Aplikasi

Kalau ada update:
1. Kamu build ulang → dapat file exe baru
2. Copy ke laptop ortu (ganti file lama)
3. Database tetap terjaga (jangan hapus `.db`)

## Backup Data

Cukup copy file `umkm-erp.db` ke USB/cloud. Itu aja.

## Catatan Penting

- **Jangan hapus** file `.db` kalau gak mau data hilang
- **Window hitam** harus tetap terbuka selama pakai aplikasi
- **Browser** bisa pakai Chrome, Edge, Firefox (jangan IE)

## File yang Dibuat Hari Ini

- `BUILD_GUIDE.md` - Panduan lengkap build
- `build.sh` / `build.bat` - Script otomatis build
- `backend/main_embed.go` - Entry point dengan embed
- `README_USER.md` - Panduan untuk ortu

## Next Steps

1. Test build di laptop kamu
2. Copy exe ke laptop ortu
3. Test jalan atau gak
4. Buat shortcut desktop
5. Kasih brief singkat ke ortu

Selamat mencoba! 🎉
