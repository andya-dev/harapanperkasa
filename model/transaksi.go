package model

import "time"

// ── Supplier ─────────────────────────────────────────────────
type Supplier struct {
	ID       string `db:"id"         json:"id"`
	Kode     string `db:"kode"       json:"kode"`
	Nama     string `db:"nama"       json:"nama"`
	Telepon  string `db:"telepon"    json:"telepon"`
	Email    string `db:"email"      json:"email"`
	Alamat   string `db:"alamat"     json:"alamat"`
	IsActive bool   `db:"is_active"  json:"is_active"`

	CreatedAt time.Time `db:"created_at" json:"created_at"`
	UpdatedAt time.Time `db:"updated_at" json:"updated_at"`
}

// ── Barang Masuk ─────────────────────────────────────────────
type BarangMasuk struct {
	ID          string     `db:"id"           json:"id"`
	Nomor       string     `db:"nomor"        json:"nomor"`
	GudangID    string     `db:"gudang_id"    json:"gudang_id"`
	SupplierID  *string    `db:"supplier_id"  json:"supplier_id"`
	Tanggal     time.Time  `db:"tanggal"      json:"tanggal"`
	Catatan     string     `db:"catatan"      json:"catatan"`
	TotalItem   int        `db:"total_item"   json:"total_item"`
	TotalNilai  float64    `db:"total_nilai"  json:"total_nilai"`
	Status      string     `db:"status"       json:"status"`
	CreatedBy   string     `db:"created_by"   json:"created_by"`
	ConfirmedBy *string    `db:"confirmed_by" json:"confirmed_by"`
	ConfirmedAt *time.Time `db:"confirmed_at" json:"confirmed_at"`
	CreatedAt   time.Time  `db:"created_at"   json:"created_at"`
	UpdatedAt   time.Time  `db:"updated_at"   json:"updated_at"`

	VehicleID     *string `db:"vehicle_id"   json:"vehicle_id"`
	VehiclePlat   string  `db:"vehicle_plat"   json:"vehicle_plat,omitempty"`
	VehicleDriver string  `db:"vehicle_driver" json:"vehicle_driver,omitempty"`

	GudangNama   string              `db:"gudang_nama"   json:"gudang_nama,omitempty"`
	SupplierNama string              `db:"supplier_nama" json:"supplier_nama,omitempty"`
	Detail       []BarangMasukDetail `db:"-" json:"detail,omitempty"`
}

type BarangMasukDetail struct {
	ID            string  `db:"id"              json:"id"`
	BarangMasukID string  `db:"barang_masuk_id" json:"barang_masuk_id"`
	BarangID      string  `db:"barang_id"       json:"barang_id"`
	Jumlah        int     `db:"jumlah"          json:"jumlah"`
	HargaSatuan   float64 `db:"harga_satuan"    json:"harga_satuan"`
	Subtotal      float64 `db:"subtotal"        json:"subtotal"`

	// Joined
	BarangNama string `db:"barang_nama" json:"barang_nama,omitempty"`
	BarangKode string `db:"barang_kode" json:"barang_kode,omitempty"`
	SatuanNama string `db:"satuan_nama" json:"satuan_nama,omitempty"`
}

// ── Barang Keluar ─────────────────────────────────────────────
type BarangKeluar struct {
	ID          string     `db:"id"           json:"id"`
	Nomor       string     `db:"nomor"        json:"nomor"`
	GudangID    string     `db:"gudang_id"    json:"gudang_id"`
	Tujuan      string     `db:"tujuan"       json:"tujuan"`
	Tanggal     time.Time  `db:"tanggal"      json:"tanggal"`
	Catatan     string     `db:"catatan"      json:"catatan"`
	TotalItem   int        `db:"total_item"   json:"total_item"`
	TotalNilai  float64    `db:"total_nilai"  json:"total_nilai"`
	Status      string     `db:"status"       json:"status"`
	CreatedBy   string     `db:"created_by"   json:"created_by"`
	ConfirmedBy *string    `db:"confirmed_by" json:"confirmed_by"`
	ConfirmedAt *time.Time `db:"confirmed_at" json:"confirmed_at"`
	CreatedAt   time.Time  `db:"created_at"   json:"created_at"`
	UpdatedAt   time.Time  `db:"updated_at"   json:"updated_at"`

	VehicleID     *string `db:"vehicle_id"   json:"vehicle_id"`
	VehiclePlat   string  `db:"vehicle_plat"   json:"vehicle_plat,omitempty"`
	VehicleDriver string  `db:"vehicle_driver" json:"vehicle_driver,omitempty"`

	// Joined
	GudangNama string               `db:"gudang_nama" json:"gudang_nama,omitempty"`
	Detail     []BarangKeluarDetail `db:"-" json:"detail,omitempty"`
}

type BarangKeluarDetail struct {
	ID             string  `db:"id"               json:"id"`
	BarangKeluarID string  `db:"barang_keluar_id" json:"barang_keluar_id"`
	BarangID       string  `db:"barang_id"        json:"barang_id"`
	Jumlah         int     `db:"jumlah"           json:"jumlah"`
	HargaSatuan    float64 `db:"harga_satuan"     json:"harga_satuan"`
	Subtotal       float64 `db:"subtotal"         json:"subtotal"`

	// Joined
	BarangNama string `db:"barang_nama" json:"barang_nama,omitempty"`
	BarangKode string `db:"barang_kode" json:"barang_kode,omitempty"`
	SatuanNama string `db:"satuan_nama" json:"satuan_nama,omitempty"`
}

type BarangKeluarHistoryRow struct {
	No         int       `db:"-"             json:"no"`
	Nomor      string    `db:"nomor"         json:"nomor"`
	Tanggal    time.Time `db:"tanggal"       json:"tanggal"`
	Kategori   string    `db:"kategori_nama" json:"kategori"`
	PlatNomor  string    `db:"plat_nomor"    json:"vehicle"`
	Driver     string    `db:"driver"        json:"driver"`
	BarangNama string    `db:"barang_nama"   json:"sparepart"`
	Jumlah     int       `db:"jumlah"        json:"qty"`
	Status     string    `db:"status"        json:"status"`
}

type BarangKeluarHistoryFilter struct {
	PlatNomor     string `query:"plat_nomor"`     // search by text
	Driver        string `query:"driver"`         // search by text
	Kategori      string `query:"kategori"`       // search by text
	Sparepart     string `query:"sparepart"`      // search by text
	QtyMin        string `query:"qty_min"`        // filter qty >= n
	QtyMax        string `query:"qty_max"`        // filter qty <= n
	TanggalDari   string `query:"tanggal_dari"`   // YYYY-MM-DD
	TanggalSampai string `query:"tanggal_sampai"` // YYYY-MM-DD
}

// ── Mutasi Stok (log) ─────────────────────────────────────────
type MutasiStok struct {
	ID          string    `db:"id"            json:"id"`
	BarangID    string    `db:"barang_id"     json:"barang_id"`
	GudangID    string    `db:"gudang_id"     json:"gudang_id"`
	Tipe        string    `db:"tipe"          json:"tipe"`
	ReferensiID *string   `db:"referensi_id"  json:"referensi_id"`
	ReferensiNo string    `db:"referensi_no"  json:"referensi_no"`
	Jumlah      int       `db:"jumlah"        json:"jumlah"`
	StokSebelum int       `db:"stok_sebelum"  json:"stok_sebelum"`
	StokSesudah int       `db:"stok_sesudah"  json:"stok_sesudah"`
	CreatedBy   string    `db:"created_by"    json:"created_by"`
	CreatedAt   time.Time `db:"created_at"    json:"created_at"`

	// Joined
	BarangNama string `db:"barang_nama" json:"barang_nama,omitempty"`
	GudangNama string `db:"gudang_nama" json:"gudang_nama,omitempty"`
}

// ── Requests ─────────────────────────────────────────────────
type CreateSupplierRequest struct {
	Kode    string `json:"kode"    validate:"required,max=20"`
	Nama    string `json:"nama"    validate:"required,max=150"`
	Telepon string `json:"telepon" validate:"max=20"`
	Email   string `json:"email"   validate:"omitempty,email"`
	Alamat  string `json:"alamat"`
}

type DetailMasukRequest struct {
	BarangID    string  `json:"barang_id"    validate:"required,uuid"`
	Jumlah      int     `json:"jumlah"       validate:"required,min=1"`
	HargaSatuan float64 `json:"harga_satuan" validate:"min=0"`
}

type CreateBarangMasukRequest struct {
	GudangID   string  `json:"gudang_id"  validate:"required,uuid"`
	SupplierID *string `json:"supplier_id"`
	VehicleID  *string `json:"vehicle_id"  validate:"omitempty,uuid"`

	Tanggal string               `json:"tanggal"    validate:"required"` // YYYY-MM-DD
	Catatan string               `json:"catatan"`
	Detail  []DetailMasukRequest `json:"detail"     validate:"required,min=1,dive"`
}

type DetailKeluarRequest struct {
	BarangID    string  `json:"barang_id"    validate:"required,uuid"`
	Jumlah      int     `json:"jumlah"       validate:"required,min=1"`
	HargaSatuan float64 `json:"harga_satuan" validate:"min=0"`
}

type CreateBarangKeluarRequest struct {
	GudangID  string                `json:"gudang_id" validate:"required,uuid"`
	VehicleID *string               `json:"vehicle_id" validate:"omitempty,uuid"`
	Tujuan    string                `json:"tujuan"    validate:"required"`
	Tanggal   string                `json:"tanggal"   validate:"required"` // YYYY-MM-DD
	Catatan   string                `json:"catatan"`
	Detail    []DetailKeluarRequest `json:"detail"    validate:"required,min=1,dive"`
}
