# UMKM ERP - Build Guide (Single Executable)

Panduan membuat single executable untuk laptop orang tua (tinggal klik 2x).

## Overview

Hasil akhir:
- **1 file executable** (`umkm-erp.exe` di Windows atau `umkm-erp` di Mac/Linux)
- **1 file database** (`umkm-erp.db` - SQLite, auto-create)
- Tinggal klik 2x, buka browser ke `http://localhost:8080`

## Prerequisites (di laptop development kamu)

- Go 1.21+
- Node.js 18+

## Build Steps

### Step 1: Build Frontend (Static Files)

```bash
cd frontend

# Install dependencies
npm install

# Build static files (output ke frontend/dist)
npm run build
```

### Step 2: Copy Frontend ke Backend

```bash
# Copy folder dist ke backend/embed
cp -r frontend/dist backend/embed/static
```

### Step 3: Build Single Executable

```bash
cd backend

# Build untuk Windows (dari Mac/Linux)
GOOS=windows GOARCH=amd64 go build -o umkm-erp.exe

# Build untuk Mac (Intel)
GOOS=darwin GOARCH=amd64 go build -o umkm-erp-mac

# Build untuk Mac (Apple Silicon)
GOOS=darwin GOARCH=arm64 go build -o umkm-erp-mac-arm

# Build untuk Linux
GOOS=linux GOARCH=amd64 go build -o umkm-erp-linux
```

## File yang Dibutuhkan di Laptop Ortu

```
C:\UMKM-ERP\
├── umkm-erp.exe          ← Executable (tinggal klik 2x)
└── .env                  ← Konfigurasi (optional)
```

File `.env` (buat di Notepad, save as `.env`):
```
PORT=8080
JWT_SECRET=rahasia-warung-123
```

Kalau gak ada `.env`, default akan dipakai.

## Cara Pakai di Laptop Ortu

1. **Klik 2x** `umkm-erp.exe`
2. Tunggu sampai muncul window hitam (command prompt) dengan tulisan "Server running on :8080"
3. Buka browser (Chrome/Edge/Firefox)
4. Ketik di address bar: `http://localhost:8080`
5. Login dengan:
   - Email: `admin@warung.com`
   - Password: `password`

## Shortcut (Opsional)

Buat shortcut di Desktop:
1. Right-click `umkm-erp.exe` → Send to → Desktop (create shortcut)
2. Rename jadi "Warung Digital"
3. Ortu tinggal klik icon di desktop

## Auto-Start (Opsional - Windows)

Kalau mau auto-start saat Windows nyala:

1. Tekan `Win + R`, ketik `shell:startup`, tekan Enter
2. Copy shortcut `umkm-erp.exe` ke folder yang terbuka
3. Sekarang setiap Windows nyala, server otomatis jalan

## Troubleshooting

### Port sudah dipakai
Edit file `.env`, ganti port:
```
PORT=3000
```
Lalu akses `http://localhost:3000`

### Database locked
Hapus file `umkm-erp.db`, lalu jalankan ulang (data akan hilang, tapi fresh start).

### Antivirus block
Tambahkan folder ke exception antivirus, atau klik "Run anyway" kalau Windows SmartScreen muncul.

## Development Mode (untuk kamu)

Kalau mau develop lagi:

```bash
# Terminal 1 - Backend
cd backend
go run main.go seed.go

# Terminal 2 - Frontend
cd frontend
npm run dev
```

Akses: `http://localhost:3000`

## Catatan Penting

- **Database SQLite** tersimpan di file `umkm-erp.db` (sama folder dengan exe)
- **Backup** cukup copy file `umkm-erp.db` ke USB/cloud
- **Update** cukup ganti file exe, database tetap terjaga
- **Port 8080** harus free (gak dipakai aplikasi lain)

## Tech Stack

- **Backend**: Go + Gin + GORM + SQLite
- **Frontend**: Next.js 14 (static export) + Tailwind + React Query
- **Embed**: Go embed filesystem (frontend jadi bagian dari binary)

## Support

Kalau ada error, cek:
1. Window command prompt gak tertutup (harus tetap terbuka)
2. Port 8080 gak dipakai aplikasi lain
3. File `.env` formatnya benar (kalau ada)
