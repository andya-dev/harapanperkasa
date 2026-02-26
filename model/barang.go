package model

import "time"

// ── Kategori & Satuan ────────────────────────────────────────
type KategoriBarang struct {
	ID        int       `db:"id"         json:"id"`
	Nama      string    `db:"nama"       json:"nama"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
}

type Satuan struct {
	ID   int    `db:"id"   json:"id"`
	Nama string `db:"nama" json:"nama"`
}

// ── Barang (Item Master) ─────────────────────────────────────
type Barang struct {
	ID          string    `db:"id"           json:"id"`
	Kode        string    `db:"kode"         json:"kode"`
	Nama        string    `db:"nama"         json:"nama"`
	Deskripsi   string    `db:"deskripsi"    json:"deskripsi"`
	KategoriID  *int      `db:"kategori_id"  json:"kategori_id"`
	SatuanID    int       `db:"satuan_id"    json:"satuan_id"`
	HargaBeli   float64   `db:"harga_beli"   json:"harga_beli"`
	HargaJual   float64   `db:"harga_jual"   json:"harga_jual"`
	StokMinimum int       `db:"stok_minimum" json:"stok_minimum"`
	IsActive    bool      `db:"is_active"    json:"is_active"`
	CreatedBy   string    `db:"created_by"   json:"created_by"`
	CreatedAt   time.Time `db:"created_at"   json:"created_at"`
	UpdatedAt   time.Time `db:"updated_at"   json:"updated_at"`
	ImageUrl    *string   `db:"image_url" json:"image_url"`
	// Joined
	KategoriNama string `db:"kategori_nama" json:"kategori_nama,omitempty"`
	SatuanNama   string `db:"satuan_nama"   json:"satuan_nama,omitempty"`
}

// ── Stok per Gudang ──────────────────────────────────────────
type Stok struct {
	ID        string    `db:"id"         json:"id"`
	BarangID  string    `db:"barang_id"  json:"barang_id"`
	GudangID  string    `db:"gudang_id"  json:"gudang_id"`
	Jumlah    int       `db:"jumlah"     json:"jumlah"`
	UpdatedAt time.Time `db:"updated_at" json:"updated_at"`

	// Joined
	BarangNama string `db:"barang_nama"  json:"barang_nama,omitempty"`
	BarangKode string `db:"barang_kode"  json:"barang_kode,omitempty"`
	GudangNama string `db:"gudang_nama"  json:"gudang_nama,omitempty"`
	SatuanNama string `db:"satuan_nama"  json:"satuan_nama,omitempty"`
}

// ── Requests ─────────────────────────────────────────────────
type CreateBarangRequest struct {
	Kode        string  `json:"kode"         validate:"required,max=50"`
	Nama        string  `json:"nama"         validate:"required,max=200"`
	Deskripsi   string  `json:"deskripsi"`
	KategoriID  *int    `json:"kategori_id"`
	SatuanID    int     `json:"satuan_id"    validate:"required,min=1"`
	HargaBeli   float64 `json:"harga_beli"   validate:"min=0"`
	HargaJual   float64 `json:"harga_jual"   validate:"min=0"`
	StokMinimum int     `json:"stok_minimum" validate:"min=0"`
	ImageUrl    string  `json:"image_url"`
}

type UpdateBarangRequest struct {
	Nama        string  `json:"nama"         validate:"required,max=200"`
	Deskripsi   string  `json:"deskripsi"`
	KategoriID  *int    `json:"kategori_id"`
	SatuanID    int     `json:"satuan_id"    validate:"required,min=1"`
	HargaBeli   float64 `json:"harga_beli"   validate:"min=0"`
	HargaJual   float64 `json:"harga_jual"   validate:"min=0"`
	StokMinimum int     `json:"stok_minimum" validate:"min=0"`
	IsActive    *bool   `json:"is_active"    validate:"required"`
	ImageUrl    string  `json:"image_url"`
}

type TambahStokRequest struct {
	BarangID string `json:"barang_id" validate:"required,uuid"`
	GudangID string `json:"gudang_id" validate:"required,uuid"`
	Jumlah   int    `json:"jumlah"    validate:"required,min=1"`
}

type CreateKategoriRequest struct {
	Nama string `json:"nama" validate:"required,max=100"`
}
