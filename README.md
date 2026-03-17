# UMKM ERP - Sistem Manajemen Warung

Sistem ERP sederhana untuk UMKM warung makan dan minuman. Dibangun dengan **Next.js** (frontend) dan **Golang** (backend).

![Version](https://img.shields.io/badge/version-1.0.0-blue.svg)
![License](https://img.shields.io/badge/license-MIT-green.svg)

## ✨ Fitur

- ✅ **Dashboard** - Ringkasan penjualan, stok menipis, transaksi terbaru
- ✅ **Kasir (POS)** - Interface kasir dengan kategori produk, keranjang, dan multi metode pembayaran
- ✅ **Manajemen Produk** - CRUD produk dengan kategori (makanan, minuman, snack)
- ✅ **Manajemen Stok** - Tracking stok otomatis saat transaksi, alert stok menipis
- ✅ **Riwayat Transaksi** - Lihat semua transaksi dengan detail item
- ✅ **Laporan** - Grafik penjualan, produk terlaris, profit analysis
- ✅ **Analisis Finansial** - COGS, BEP (Break Even Point), ROI
- ✅ **Autentikasi** - JWT-based auth dengan role (admin, cashier)
- ✅ **Dark Mode** - Toggle light/dark theme
- ✅ **Responsive** - Mobile-friendly interface

## 🛠 Tech Stack

### Backend (Go)
- **Framework:** Gin
- **ORM:** GORM
- **Database:** SQLite (bisa diganti PostgreSQL/MySQL)
- **Auth:** JWT

### Frontend (Next.js)
- **Framework:** Next.js 14 (App Router)
- **Language:** TypeScript
- **Styling:** Tailwind CSS
- **State:** Zustand (with persistence)
- **Data Fetching:** TanStack Query (React Query)
- **Charts:** Recharts
- **Icons:** Lucide React

## 📁 Struktur Folder

```
umkm-erp/
├── backend/                 # Go Backend
│   ├── config/             # Database config
│   ├── internal/
│   │   ├── handler/        # HTTP handlers
│   │   ├── model/          # Data models
│   │   ├── repository/     # Database operations
│   │   └── service/        # Business logic
│   ├── go.mod
│   ├── main.go
│   └── seed.go             # Sample data
│
└── frontend/               # Next.js Frontend
    ├── app/                # App router pages
    │   ├── dashboard/
    │   ├── pos/
    │   ├── products/
    │   ├── orders/
    │   └── reports/
    ├── components/
    │   ├── layout/
    │   └── providers/
    ├── lib/
    │   ├── api/            # API clients
    │   └── store/          # Zustand stores
    └── package.json
```

## 🚀 Cara Install & Menjalankan

### Prerequisites
- Go 1.21+
- Node.js 18+
- npm atau yarn

### 1. Clone Repository

```bash
git clone <repository-url>
cd umkm-erp
```

### 2. Jalankan Backend

```bash
cd backend

# Install dependencies
go mod tidy

# Jalankan server
go run main.go seed.go

# Server berjalan di http://localhost:8080
```

### 3. Jalankan Frontend

```bash
cd frontend

# Install dependencies
npm install

# Jalankan dev server
npm run dev

# Akses di http://localhost:3000
```

### 4. Login

Buka http://localhost:3000 dan login dengan:
- **Email:** admin@warung.com
- **Password:** password

## 📊 Kategori Produk Default

| Kategori | Produk |
|----------|--------|
| **Makanan** | Nasi Rames, Nasi Goreng, Mie Goreng, Ayam Goreng, Nasi Uduk |
| **Minuman** | Es Teh Manis, Es Teh Tawar, Es Kopi Susu, Es Jeruk, Air Mineral |
| **Snack** | Tempe Goreng, Tahu Goreng, Bakwan, Pisang Goreng, Cireng |

## 🔌 API Endpoints

### Auth
| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/api/v1/auth/register` | Register user |
| POST | `/api/v1/auth/login` | Login |

### Products
| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/v1/products` | List products |
| GET | `/api/v1/products/:id` | Get product detail |
| POST | `/api/v1/products` | Create product |
| PUT | `/api/v1/products/:id` | Update product |
| DELETE | `/api/v1/products/:id` | Delete product |

### Inventory
| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/v1/inventory` | List inventory |
| GET | `/api/v1/inventory/low-stock` | Get low stock items |
| POST | `/api/v1/inventory/adjust/:product_id` | Adjust stock |

### Orders
| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/v1/orders` | List orders |
| GET | `/api/v1/orders/:id` | Get order detail |
| POST | `/api/v1/orders` | Create order |
| PUT | `/api/v1/orders/:id/status` | Update order status |

### Reports
| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/v1/reports/daily` | Daily report |
| GET | `/api/v1/reports/sales` | Sales report |
| GET | `/api/v1/reports/products` | Product sales report |

### Financial
| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/v1/financial/cogs` | COGS report |
| GET | `/api/v1/financial/bep` | Break Even Point analysis |
| GET | `/api/v1/financial/roi` | ROI analysis |
| GET | `/api/v1/financial/summary` | Financial summary |

## 🎨 Theme (Light/Dark Mode)

- Klik icon **🌙/☀️** di sidebar untuk toggle theme
- Pilih **System** untuk mengikuti pengaturan OS
- Theme tersimpan di localStorage

## 💡 Tips Penggunaan

1. **Tambah Produk** - Masuk ke menu Produk → Tambah Produk
2. **Atur Stok** - Stok otomatis berkurang saat transaksi, tambah stok di menu Produk
3. **Gunakan POS** - Menu Kasir untuk transaksi cepat
4. **Cek Laporan** - Menu Laporan untuk analisis penjualan, COGS, BEP, ROI
5. **Dark Mode** - Klik icon bulan/matahari di sidebar

## 🔧 Development

### Menambah Fitur Baru

**Backend:**
1. Tambah model di `internal/model/`
2. Buat repository di `internal/repository/`
3. Buat service di `internal/service/`
4. Buat handler di `internal/handler/`
5. Register route di `main.go`

**Frontend:**
1. Tambah API client di `lib/api/`
2. Buat page di `app/`
3. Tambah komponen di `components/`

## 🚀 Deployment

### Backend
```bash
cd backend
go build -o umkm-erp-server
./umkm-erp-server
```

### Frontend
```bash
cd frontend
npm run build
# Deploy folder `out` atau `dist`
```

## 📝 Environment Variables

### Backend (.env)
```env
DB_PATH=umkm_erp.db
JWT_SECRET=your-secret-key
PORT=8080
```

### Frontend (.env.local)
```env
NEXT_PUBLIC_API_URL=http://localhost:8080/api/v1
```

## 🐛 Troubleshooting

### Port already in use
```bash
# Kill process di port 8080
lsof -ti:8080 | xargs kill -9
```

### Database locked
```bash
# Hapus database dan jalankan ulang
rm backend/umkm_erp.db
cd backend && go run main.go seed.go
```

### Frontend tidak bisa diakses
```bash
# Restart frontend
cd frontend
npm run dev
```

## 📄 License

MIT License - Free to use and modify.

---

Dibuat dengan ❤️ untuk UMKM Indonesia
