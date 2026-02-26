# 📦 Warehouse API

REST API manajemen gudang berbasis **Go + Fiber**, dengan sistem autentikasi JWT, manajemen barang, transaksi masuk/keluar, dan audit trail stok.

---

## 🛠 Tech Stack

| Layer | Package |
|---|---|
| Framework | `gofiber/fiber/v2` |
| Database | PostgreSQL via `jmoiron/sqlx` |
| Auth | JWT (`golang-jwt/jwt/v5`) |
| Password | Argon2i (`golang.org/x/crypto`) |
| Validation | `go-playground/validator/v10` |

---

## 🚀 Cara Menjalankan

```bash
# 1. Copy env
cp .env.example .env
# Edit .env sesuai konfigurasi database kamu

# 2. Jalankan schema (urutan penting!)
psql -U postgres -d warehouse_db -f schema.sql           # users, roles, refresh_tokens
psql -U postgres -d warehouse_db -f schema_warehouse.sql # gudang, barang, stok, transaksi

# 3. Install dependencies
go mod tidy

# 4. Run
go run main.go
```

---

## 👥 Role & Akses

| role_id | Nama | Keterangan |
|---|---|---|
| `1` | `owner` | Akses penuh ke semua fitur |
| `2` | `head_warehouse` | Kelola gudang, barang, konfirmasi transaksi |
| `3` | `admin_warehouse` | Buat transaksi masuk/keluar, lihat data |

> User dibuat manual langsung ke DB. Register via API bisa dipakai untuk setup awal.

---

## 🗂 Struktur Proyek

```
warehouse-app/
├── main.go                        ← Entry point, Dependency Injection
├── config/         config.go      ← Load env vars
├── lib/            database.go    ← Koneksi PostgreSQL (sqlx)
├── model/
│   ├── user.go                    ← Struct: User, Role, RefreshToken
│   ├── request.go                 ← DTO: LoginRequest, RegisterRequest
│   ├── gudang.go                  ← Struct + Request: Gudang
│   ├── barang.go                  ← Struct + Request: Barang, Stok, Kategori, Satuan
│   └── transaksi.go               ← Struct + Request: Supplier, BarangMasuk, BarangKeluar, Mutasi
├── repository/
│   ├── user_repository.go
│   ├── token_repository.go
│   ├── gudang_repository.go
│   ├── barang_repository.go
│   └── transaksi_repository.go
├── services/
│   ├── auth_service.go
│   ├── gudang_service.go
│   ├── barang_service.go
│   └── transaksi_service.go
├── controllers/
│   ├── auth_controller.go
│   ├── gudang_controller.go
│   ├── barang_controller.go
│   └── transaksi_controller.go
├── middlewares/
│   └── auth_middleware.go         ← VerifyUser + RequireRole
├── routes/
│   └── routes.go                  ← Semua routing
└── utils/
    ├── password.go                ← Argon2i hash/verify
    ├── jwt.go                     ← Generate & parse token
    ├── response.go                ← Helper response JSON
    ├── validator.go               ← Validasi struct
    └── nomor.go                   ← Generate nomor transaksi (BM-20240101-0001)
```

---

## 🔐 Authentication Flow

### Register
```
POST /api/auth/register
Body: { name, email, password, role_id }

→ Validasi input
→ Cek email duplikat
→ Hash password (argon2i)
→ Simpan user ke DB
→ Generate access_token (JWT, expire: 24 jam)
→ Generate refresh_token (JWT, expire: 7 hari) → simpan ke DB
→ Return: { access_token, refresh_token, user }
```

### Login
```
POST /api/auth/login
Body: { email, password }

→ Cari user by email
→ Cek is_active
→ Verify password (argon2i compare)
→ Generate access_token + refresh_token
→ Return: { access_token, refresh_token, user }
```

### Refresh Token
```
POST /api/auth/refresh
Body: { refresh_token }

→ Validasi JWT refresh token
→ Cek token ada di DB (belum direvoke)
→ Cek belum expired
→ Hapus token lama (rotate)
→ Issue token baru
→ Return: { access_token, refresh_token, user }
```

### Me (Data diri)
```
GET /api/auth/me
Header: Authorization: Bearer <access_token>

→ Middleware VerifyUser parse JWT
→ Ambil user dari DB by ID (dari claims)
→ Return: { user }
```

### Logout
```
POST /api/auth/logout
Header: Authorization: Bearer <access_token>
Body: { refresh_token }

→ Hapus refresh_token dari DB
→ Return: { message: "logged out" }
```

---

## 🏭 Gudang Flow

> **Akses:** Owner, Head Warehouse

```
GET    /api/gudang           → List semua gudang
GET    /api/gudang/:id       → Detail gudang
GET    /api/gudang/:id/stok  → Semua stok barang di gudang ini
POST   /api/gudang           → Buat gudang baru
PUT    /api/gudang/:id       → Update gudang (nama, alamat, kota, is_active)
DELETE /api/gudang/:id       → Hapus gudang
```

### Buat Gudang
```
POST /api/gudang
Body: { kode, nama, alamat, kota }

→ Cek kode belum dipakai
→ Simpan ke DB
→ Return: { gudang }
```

---

## 📦 Barang Flow

### Master Barang

> **Read:** Semua role | **Write (CUD):** Owner, Head Warehouse

```
GET    /api/barang?search=   → List barang (bisa filter nama/kode)
GET    /api/barang/:id       → Detail barang
POST   /api/barang           → Tambah barang baru
PUT    /api/barang/:id       → Update barang
DELETE /api/barang/:id       → Hapus barang
```

#### Body Buat Barang
```json
{
  "kode": "BRG-001",
  "nama": "Baut M8",
  "deskripsi": "Baut hex ukuran M8",
  "kategori_id": 1,
  "satuan_id": 1,
  "harga_beli": 500,
  "harga_jual": 750,
  "stok_minimum": 100
}
```

### Kategori & Satuan

```
GET  /api/barang/kategori  → List semua kategori
POST /api/barang/kategori  → Buat kategori baru  (Owner, Head)
GET  /api/barang/satuan    → List semua satuan (pcs, kg, box, dll)
```

### Stok per Barang

```
GET /api/barang/:id/stok   → Lihat stok barang ini di semua gudang
```

```json
// Response contoh
[
  { "gudang_nama": "Gudang Utama", "jumlah": 250, "satuan_nama": "pcs" },
  { "gudang_nama": "Gudang Cabang", "jumlah": 80, "satuan_nama": "pcs" }
]
```

### Tambah Stok Manual

> Digunakan untuk input stok awal atau koreksi manual

```
POST /api/barang/tambah-stok
Body: { barang_id, gudang_id, jumlah }

→ Upsert stok (INSERT ON CONFLICT UPDATE)
→ Catat ke mutasi_stok (tipe: "masuk", referensi_no: "MANUAL")
→ Return: { stok }
```

---

## 🚚 Supplier Flow

> **Akses:** Owner, Head Warehouse

```
GET  /api/supplier      → List semua supplier
GET  /api/supplier/:id  → Detail supplier
POST /api/supplier      → Buat supplier baru
```

#### Body Buat Supplier
```json
{
  "kode": "SUP-001",
  "nama": "PT Maju Jaya",
  "telepon": "021-12345678",
  "email": "supplier@majujaya.com",
  "alamat": "Jl. Industri No. 10, Jakarta"
}
```

---

## 📥 Barang Masuk Flow

> **Buat:** Semua role | **Konfirmasi/Batal:** Owner, Head Warehouse

```
GET   /api/barang-masuk?gudang_id=&status=  → List transaksi masuk
GET   /api/barang-masuk/:id                 → Detail + detail items
POST  /api/barang-masuk                     → Buat transaksi baru (status: draft)
PATCH /api/barang-masuk/:id/konfirmasi      → Konfirmasi → stok bertambah
PATCH /api/barang-masuk/:id/batal           → Batalkan (hanya draft)
```

### Flow Lengkap Barang Masuk

```
1. POST /api/barang-masuk
   ┌─────────────────────────────────────────────────┐
   │ Body: {                                          │
   │   gudang_id, supplier_id (opsional),             │
   │   tanggal: "2024-01-15",                         │
   │   catatan: "Pembelian rutin",                    │
   │   detail: [                                      │
   │     { barang_id, jumlah, harga_satuan },         │
   │     { barang_id, jumlah, harga_satuan }          │
   │   ]                                              │
   │ }                                                │
   └─────────────────────────────────────────────────┘
   → Generate nomor otomatis: BM-20240115-0001
   → Hitung total_item, total_nilai
   → Simpan header barang_masuk (status: "draft")
   → Simpan semua detail ke barang_masuk_detail
   → Return: { barang_masuk + detail }

2. PATCH /api/barang-masuk/:id/konfirmasi
   → Cek status == "draft"
   → Loop semua detail:
      - Tambah stok via UpsertStok(+jumlah)
      - Catat mutasi_stok (tipe: "masuk", referensi_no: nomor BM)
   → Update status → "confirmed"
   → Return: success message

3. PATCH /api/barang-masuk/:id/batal
   → Cek status == "draft"
   → Update status → "cancelled"
   → Stok TIDAK berubah
```

---

## 📤 Barang Keluar Flow

> **Buat:** Semua role | **Konfirmasi/Batal:** Owner, Head Warehouse

```
GET   /api/barang-keluar?gudang_id=&status=  → List transaksi keluar
GET   /api/barang-keluar/:id                 → Detail + detail items
POST  /api/barang-keluar                     → Buat transaksi baru (status: draft)
PATCH /api/barang-keluar/:id/konfirmasi      → Konfirmasi → stok berkurang
PATCH /api/barang-keluar/:id/batal           → Batalkan (hanya draft)
```

### Flow Lengkap Barang Keluar

```
1. POST /api/barang-keluar
   ┌─────────────────────────────────────────────────┐
   │ Body: {                                          │
   │   gudang_id,                                     │
   │   tujuan: "Toko Cabang Bekasi",                  │
   │   tanggal: "2024-01-15",                         │
   │   catatan: "Pengiriman mingguan",                │
   │   detail: [                                      │
   │     { barang_id, jumlah, harga_satuan },         │
   │     { barang_id, jumlah, harga_satuan }          │
   │   ]                                              │
   │ }                                                │
   └─────────────────────────────────────────────────┘
   → Validasi stok tersedia untuk setiap barang
      ✗ Jika stok < jumlah → Error 400 "stok tidak mencukupi"
   → Generate nomor otomatis: BK-20240115-0001
   → Hitung total_item, total_nilai
   → Simpan header + detail (status: "draft")
   → Return: { barang_keluar + detail }

2. PATCH /api/barang-keluar/:id/konfirmasi
   → Cek status == "draft"
   → Final stock check ulang (race condition guard)
   → Loop semua detail:
      - Kurangi stok via UpsertStok(-jumlah)
      - Catat mutasi_stok (tipe: "keluar", referensi_no: nomor BK)
   → Update status → "confirmed"
   → Return: success message

3. PATCH /api/barang-keluar/:id/batal
   → Cek status == "draft"
   → Update status → "cancelled"
   → Stok TIDAK berubah
```

---

## 📊 Mutasi Stok Flow

> Audit trail lengkap semua pergerakan stok

```
GET /api/mutasi?barang_id=<uuid>&gudang_id=<uuid>
```

| Query Param | Wajib | Keterangan |
|---|---|---|
| `barang_id` | ✅ | Filter by barang |
| `gudang_id` | ❌ | Filter by gudang (opsional) |

```json
// Response contoh
[
  {
    "tipe": "masuk",
    "referensi_no": "BM-20240115-0001",
    "jumlah": 100,
    "stok_sebelum": 50,
    "stok_sesudah": 150,
    "barang_nama": "Baut M8",
    "gudang_nama": "Gudang Utama",
    "created_at": "2024-01-15T10:30:00Z"
  },
  {
    "tipe": "keluar",
    "referensi_no": "BK-20240115-0001",
    "jumlah": -30,
    "stok_sebelum": 150,
    "stok_sesudah": 120,
    "barang_nama": "Baut M8",
    "gudang_nama": "Gudang Utama",
    "created_at": "2024-01-15T14:00:00Z"
  }
]
```

Tipe mutasi yang mungkin muncul:

| Tipe | Sumber | Jumlah |
|---|---|---|
| `masuk` | Konfirmasi Barang Masuk | Positif |
| `keluar` | Konfirmasi Barang Keluar | Negatif |
| `masuk` | Tambah Stok Manual | Positif |
| `opname` | Stok Opname (future) | +/- |

---

## 🔒 Ringkasan Akses per Endpoint

| Endpoint | Admin Warehouse | Head Warehouse | Owner |
|---|:---:|:---:|:---:|
| Auth (register/login/me) | ✅ | ✅ | ✅ |
| Lihat barang & stok | ✅ | ✅ | ✅ |
| Lihat barang masuk/keluar | ✅ | ✅ | ✅ |
| Buat barang masuk/keluar | ✅ | ✅ | ✅ |
| Tambah/edit/hapus barang | ❌ | ✅ | ✅ |
| Kelola gudang & supplier | ❌ | ✅ | ✅ |
| Konfirmasi/batal transaksi | ❌ | ✅ | ✅ |
| Mutasi stok history | ✅ | ✅ | ✅ |

---

## 📋 Format Response

Semua response menggunakan format seragam:

```json
// Success
{
  "success": true,
  "message": "barang berhasil ditambahkan",
  "data": { ... }
}

// Error
{
  "success": false,
  "error": "stok tidak mencukupi (tersedia: 10, diminta: 50)"
}
```

| HTTP Code | Kondisi |
|---|---|
| `200` | OK |
| `201` | Created |
| `400` | Bad Request / Validasi gagal |
| `401` | Unauthorized (token invalid/expired) |
| `403` | Forbidden (role tidak cukup) |
| `404` | Data tidak ditemukan |
| `500` | Internal Server Error |

---

## 🔄 Nomor Transaksi Otomatis

Format: `{PREFIX}-{YYYYMMDD}-{SEQ}`

| Prefix | Untuk |
|---|---|
| `BM` | Barang Masuk |
| `BK` | Barang Keluar |

Contoh: `BM-20240115-0003` = transaksi masuk ke-3 pada 15 Jan 2024

---

## 📌 Status Transaksi

```
draft ──→ confirmed
  └──────→ cancelled
```

- `draft` → Baru dibuat, stok belum berubah
- `confirmed` → Dikonfirmasi, stok sudah diupdate
- `cancelled` → Dibatalkan, stok tidak berubah

> ⚠️ Transaksi yang sudah `confirmed` atau `cancelled` tidak bisa diubah lagi.