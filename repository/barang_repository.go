package repository

import (
	"fmt"
	"warehouse-app/model"

	"github.com/jmoiron/sqlx"
)

type BarangRepository interface {
	FindAll(search string) ([]model.Barang, error)
	FindByID(id string) (*model.Barang, error)
	FindByKode(kode string) (*model.Barang, error)
	Create(b *model.Barang) (*model.Barang, error)
	Update(b *model.Barang) (*model.Barang, error)
	Delete(id string) error

	// Kategori
	FindAllKategori() ([]model.KategoriBarang, error)
	CreateKategori(nama string) (*model.KategoriBarang, error)

	// Satuan
	FindAllSatuan() ([]model.Satuan, error)

	// Stok
	FindStokByGudang(gudangID string) ([]model.Stok, error)
	FindStokByBarang(barangID string) ([]model.Stok, error)
	FindStok(barangID, gudangID string) (*model.Stok, error)
	UpsertStok(barangID, gudangID string, delta int) (*model.Stok, error)
	GetCurrentStok(barangID, gudangID string) (int, error)
}

type barangRepository struct{ db *sqlx.DB }

func NewBarangRepository(db *sqlx.DB) BarangRepository {
	return &barangRepository{db: db}
}

func (r *barangRepository) FindAll(search string) ([]model.Barang, error) {
	var list []model.Barang
	query := `
		SELECT b.*, COALESCE(k.nama,'') AS kategori_nama, s.nama AS satuan_nama
		FROM barang b
		LEFT JOIN kategori_barang k ON k.id = b.kategori_id
		JOIN satuan s ON s.id = b.satuan_id
		WHERE ($1 = '' OR b.nama ILIKE '%' || $1 || '%' OR b.kode ILIKE '%' || $1 || '%')
		ORDER BY b.nama`
	err := r.db.Select(&list, query, search)
	return list, err
}

func (r *barangRepository) FindByID(id string) (*model.Barang, error) {
	b := &model.Barang{}
	query := `
		SELECT b.*, COALESCE(k.nama,'') AS kategori_nama, s.nama AS satuan_nama
		FROM barang b
		LEFT JOIN kategori_barang k ON k.id = b.kategori_id
		JOIN satuan s ON s.id = b.satuan_id
		WHERE b.id = $1`
	err := r.db.Get(b, query, id)
	return b, err
}

func (r *barangRepository) FindByKode(kode string) (*model.Barang, error) {
	b := &model.Barang{}
	err := r.db.Get(b, `SELECT * FROM barang WHERE kode = $1`, kode)
	return b, err
}

func (r *barangRepository) Create(b *model.Barang) (*model.Barang, error) {
	query := `
		INSERT INTO barang (
			kode,
			nama,
			deskripsi,
			kategori_id,
			satuan_id,
			harga_beli,
			harga_jual,
			stok_minimum,
			image_url,
			is_active,
			created_by
		)
		VALUES (
			:kode,
			:nama,
			:deskripsi,
			:kategori_id,
			:satuan_id,
			:harga_beli,
			:harga_jual,
			:stok_minimum,
			:image_url,
			:is_active,
			:created_by
		)
		RETURNING *;
	`

	rows, err := r.db.NamedQuery(query, b)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var created model.Barang

	if rows.Next() {
		if err := rows.StructScan(&created); err != nil {
			return nil, err
		}
		return &created, nil
	}

	return nil, fmt.Errorf("failed to insert barang")
}

func (r *barangRepository) Update(b *model.Barang) (*model.Barang, error) {
	query := `
		UPDATE barang SET
			nama          = :nama,
			deskripsi     = :deskripsi,
			kategori_id   = :kategori_id,
			satuan_id     = :satuan_id,
			harga_beli    = :harga_beli,
			harga_jual    = :harga_jual,
			stok_minimum  = :stok_minimum,
			image_url     = :image_url,
			is_active     = :is_active,
			updated_at    = NOW()
		WHERE id = :id
		RETURNING *;
	`

	rows, err := r.db.NamedQuery(query, b)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var updated model.Barang

	if rows.Next() {
		if err := rows.StructScan(&updated); err != nil {
			return nil, err
		}
		return &updated, nil
	}

	return nil, fmt.Errorf("barang not found")
}

func (r *barangRepository) Delete(id string) error {
	_, err := r.db.Exec(`DELETE FROM barang WHERE id = $1`, id)
	return err
}

func (r *barangRepository) FindAllKategori() ([]model.KategoriBarang, error) {
	var list []model.KategoriBarang
	err := r.db.Select(&list, `SELECT * FROM kategori_barang ORDER BY nama`)
	return list, err
}

func (r *barangRepository) CreateKategori(nama string) (*model.KategoriBarang, error) {
	k := &model.KategoriBarang{}
	err := r.db.Get(k, `INSERT INTO kategori_barang (nama) VALUES ($1) RETURNING *`, nama)
	return k, err
}

func (r *barangRepository) FindAllSatuan() ([]model.Satuan, error) {
	var list []model.Satuan
	err := r.db.Select(&list, `SELECT * FROM satuan ORDER BY nama`)
	return list, err
}

func (r *barangRepository) FindStokByGudang(gudangID string) ([]model.Stok, error) {
	var list []model.Stok
	query := `
		SELECT s.*, b.nama AS barang_nama, b.kode AS barang_kode,
		       g.nama AS gudang_nama, sa.nama AS satuan_nama
		FROM stok s
		JOIN barang b ON b.id = s.barang_id
		JOIN gudang g ON g.id = s.gudang_id
		JOIN satuan sa ON sa.id = b.satuan_id
		WHERE s.gudang_id = $1
		ORDER BY b.nama`
	err := r.db.Select(&list, query, gudangID)
	return list, err
}

func (r *barangRepository) FindStokByBarang(barangID string) ([]model.Stok, error) {
	var list []model.Stok
	query := `
		SELECT s.*, b.nama AS barang_nama, b.kode AS barang_kode,
		       g.nama AS gudang_nama, sa.nama AS satuan_nama
		FROM stok s
		JOIN barang b ON b.id = s.barang_id
		JOIN gudang g ON g.id = s.gudang_id
		JOIN satuan sa ON sa.id = b.satuan_id
		WHERE s.barang_id = $1`
	err := r.db.Select(&list, query, barangID)
	return list, err
}

func (r *barangRepository) FindStok(barangID, gudangID string) (*model.Stok, error) {
	s := &model.Stok{}
	err := r.db.Get(s, `SELECT * FROM stok WHERE barang_id=$1 AND gudang_id=$2`, barangID, gudangID)
	return s, err
}

func (r *barangRepository) GetCurrentStok(barangID, gudangID string) (int, error) {
	var jumlah int
	err := r.db.Get(&jumlah,
		`SELECT COALESCE(jumlah, 0) FROM stok WHERE barang_id=$1 AND gudang_id=$2`,
		barangID, gudangID)
	if err != nil {
		return 0, nil // belum ada record = 0
	}
	return jumlah, nil
}

// UpsertStok menambah atau mengurangi stok; delta bisa negatif (keluar).
func (r *barangRepository) UpsertStok(barangID, gudangID string, delta int) (*model.Stok, error) {
	s := &model.Stok{}
	query := `
		INSERT INTO stok (barang_id, gudang_id, jumlah)
		VALUES ($1, $2, $3)
		ON CONFLICT (barang_id, gudang_id)
		DO UPDATE SET jumlah = stok.jumlah + $3, updated_at = NOW()
		RETURNING *`
	err := r.db.Get(s, query, barangID, gudangID, delta)
	return s, err
}
