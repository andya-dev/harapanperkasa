package model

import "time"

// ── Gudang ───────────────────────────────────────────────────
type Gudang struct {
	ID        string    `db:"id"         json:"id"`
	Kode      string    `db:"kode"       json:"kode"`
	Nama      string    `db:"nama"       json:"nama"`
	Alamat    string    `db:"alamat"     json:"alamat"`
	Kota      string    `db:"kota"       json:"kota"`
	IsActive  bool      `db:"is_active"  json:"is_active"`
	CreatedBy string    `db:"created_by" json:"created_by"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
	UpdatedAt time.Time `db:"updated_at" json:"updated_at"`
}

type CreateGudangRequest struct {
	Kode   string `json:"kode"   validate:"required,max=20"`
	Nama   string `json:"nama"   validate:"required,max=150"`
	Alamat string `json:"alamat"`
	Kota   string `json:"kota"   validate:"max=100"`
}

type UpdateGudangRequest struct {
	Nama     string `json:"nama"      validate:"required,max=150"`
	Alamat   string `json:"alamat"`
	Kota     string `json:"kota"      validate:"max=100"`
	IsActive *bool  `json:"is_active" validate:"required"`
}
