package model

import "time"

type Vehicle struct {
	ID         string     `db:"id"          json:"id"`
	PlatNomor  string     `db:"plat_nomor"  json:"plat_nomor"`
	Driver     string     `db:"driver"      json:"driver"`
	IsActive   bool       `db:"is_active"   json:"is_active"`
	ExpiryDate *time.Time `db:"expiry_date" json:"expiry_date"` // ✅ tambah
	Remarks    string     `db:"remarks"     json:"remarks"`     // ✅ tambah
	CreatedAt  time.Time  `db:"created_at"  json:"created_at"`
	UpdatedAt  time.Time  `db:"updated_at"  json:"updated_at"`
}

type CreateVehicleRequest struct {
	PlatNomor  string `json:"plat_nomor"  validate:"required,max=20"`
	Driver     string `json:"driver"      validate:"required,max=100"`
	ExpiryDate string `json:"expiry_date" validate:"required"` // ✅ tambah YYYY-MM-DD
	Remarks    string `json:"remarks"`                         // ✅ tambah
}

type UpdateVehicleRequest struct {
	PlatNomor  string `json:"plat_nomor"  validate:"required,max=20"`
	Driver     string `json:"driver"      validate:"required,max=100"`
	IsActive   *bool  `json:"is_active"   validate:"required"`
	ExpiryDate string `json:"expiry_date" validate:"required"` // ✅ tambah
	Remarks    string `json:"remarks"`                         // ✅ tambah
}
