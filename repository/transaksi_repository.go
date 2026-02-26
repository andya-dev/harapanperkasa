package repository

import (
	"fmt"
	"warehouse-app/model"

	"github.com/jmoiron/sqlx"
)

type TransaksiRepository interface {
	// Supplier
	FindAllSupplier() ([]model.Supplier, error)
	FindSupplierByID(id string) (*model.Supplier, error)
	CreateSupplier(s *model.Supplier) (*model.Supplier, error)
	UpdateSupplier(s *model.Supplier) (*model.Supplier, error)

	// Barang Masuk
	FindAllBarangMasuk(gudangID, status string) ([]model.BarangMasuk, error)
	FindBarangMasukByID(id string) (*model.BarangMasuk, error)
	CreateBarangMasuk(bm *model.BarangMasuk) (*model.BarangMasuk, error)
	UpdateStatusBarangMasuk(id, status, confirmedBy string) error
	GetNextSeqBarangMasuk() (int, error)
	InsertDetailBarangMasuk(d *model.BarangMasukDetail) error
	FindDetailBarangMasuk(barangMasukID string) ([]model.BarangMasukDetail, error)

	// Barang Keluar
	FindAllBarangKeluar(gudangID, status string) ([]model.BarangKeluar, error)
	FindBarangKeluarByID(id string) (*model.BarangKeluar, error)
	CreateBarangKeluar(bk *model.BarangKeluar) (*model.BarangKeluar, error)
	UpdateStatusBarangKeluar(id, status, confirmedBy string) error
	GetNextSeqBarangKeluar() (int, error)
	InsertDetailBarangKeluar(d *model.BarangKeluarDetail) error
	FindDetailBarangKeluar(barangKeluarID string) ([]model.BarangKeluarDetail, error)
	FindBarangKeluarHistory(f model.BarangKeluarHistoryFilter) ([]model.BarangKeluarHistoryRow, error)

	// Mutasi stok log
	InsertMutasi(m *model.MutasiStok) error
	FindMutasiByBarang(barangID, gudangID string) ([]model.MutasiStok, error)
}

type transaksiRepository struct{ db *sqlx.DB }

func NewTransaksiRepository(db *sqlx.DB) TransaksiRepository {
	return &transaksiRepository{db: db}
}

// ── Supplier ──────────────────────────────────────────────────

func (r *transaksiRepository) FindAllSupplier() ([]model.Supplier, error) {
	var list []model.Supplier
	err := r.db.Select(&list, `SELECT * FROM supplier WHERE is_active = TRUE ORDER BY nama`)
	return list, err
}

func (r *transaksiRepository) FindSupplierByID(id string) (*model.Supplier, error) {
	s := &model.Supplier{}
	err := r.db.Get(s, `SELECT * FROM supplier WHERE id = $1`, id)
	return s, err
}

func (r *transaksiRepository) CreateSupplier(s *model.Supplier) (*model.Supplier, error) {
	query := `
		INSERT INTO supplier (kode, nama, telepon, email, alamat)
		VALUES (:kode, :nama, :telepon, :email, :alamat)
		RETURNING *`
	rows, err := r.db.NamedQuery(query, s)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	created := &model.Supplier{}
	if rows.Next() {
		_ = rows.StructScan(created)
	}
	return created, nil
}

func (r *transaksiRepository) UpdateSupplier(s *model.Supplier) (*model.Supplier, error) {
	query := `
		UPDATE supplier SET nama=:nama, telepon=:telepon, email=:email, alamat=:alamat,
		is_active=:is_active, updated_at=NOW()
		WHERE id=:id RETURNING *`
	rows, err := r.db.NamedQuery(query, s)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	updated := &model.Supplier{}
	if rows.Next() {
		_ = rows.StructScan(updated)
	}
	return updated, nil
}

// ── Barang Masuk ──────────────────────────────────────────────

func (r *transaksiRepository) GetNextSeqBarangMasuk() (int, error) {
	var seq int
	err := r.db.Get(&seq, `SELECT COUNT(*) + 1 FROM barang_masuk WHERE DATE(created_at) = CURRENT_DATE`)
	return seq, err
}

func (r *transaksiRepository) FindAllBarangMasuk(gudangID, status string) ([]model.BarangMasuk, error) {
	var list []model.BarangMasuk
	query := `
		SELECT bm.*,
		       g.nama AS gudang_nama,
		       COALESCE(s.nama,'') AS supplier_nama,
		       COALESCE(v.plat_nomor,'') AS vehicle_plat,
		       COALESCE(v.driver,'') AS vehicle_driver
		FROM barang_masuk bm
		JOIN gudang g ON g.id = bm.gudang_id
		LEFT JOIN supplier s ON s.id = bm.supplier_id
		LEFT JOIN vehicles v ON v.id = bm.vehicle_id
		WHERE ($1 = '' OR bm.gudang_id::text = $1)
		  AND ($2 = '' OR bm.status = $2)
		ORDER BY bm.created_at DESC`
	err := r.db.Select(&list, query, gudangID, status)
	return list, err
}

func (r *transaksiRepository) FindBarangMasukByID(id string) (*model.BarangMasuk, error) {
	bm := &model.BarangMasuk{}
	query := `
		SELECT bm.*,
		       g.nama AS gudang_nama,
		       COALESCE(s.nama,'') AS supplier_nama,
		       COALESCE(v.plat_nomor,'') AS vehicle_plat,
		       COALESCE(v.driver,'') AS vehicle_driver
		FROM barang_masuk bm
		JOIN gudang g ON g.id = bm.gudang_id
		LEFT JOIN supplier s ON s.id = bm.supplier_id
		LEFT JOIN vehicles v ON v.id = bm.vehicle_id
		WHERE bm.id = $1`
	err := r.db.Get(bm, query, id)
	return bm, err
}

func (r *transaksiRepository) CreateBarangMasuk(bm *model.BarangMasuk) (*model.BarangMasuk, error) {
	query := `
		INSERT INTO barang_masuk (nomor, gudang_id, supplier_id, vehicle_id, tanggal, catatan, total_item, total_nilai, created_by)
		VALUES (:nomor, :gudang_id, :supplier_id, :vehicle_id, :tanggal, :catatan, :total_item, :total_nilai, :created_by)
		RETURNING *`
	rows, err := r.db.NamedQuery(query, bm)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	created := &model.BarangMasuk{}
	if rows.Next() {
		_ = rows.StructScan(created)
	}
	return created, nil
}

func (r *transaksiRepository) UpdateStatusBarangMasuk(id, status, confirmedBy string) error {
	_, err := r.db.Exec(`
		UPDATE barang_masuk SET status=$1, confirmed_by=$2, confirmed_at=NOW(), updated_at=NOW()
		WHERE id=$3`, status, confirmedBy, id)
	return err
}

func (r *transaksiRepository) InsertDetailBarangMasuk(d *model.BarangMasukDetail) error {
	_, err := r.db.NamedExec(`
		INSERT INTO barang_masuk_detail (barang_masuk_id, barang_id, jumlah, harga_satuan)
		VALUES (:barang_masuk_id, :barang_id, :jumlah, :harga_satuan)`, d)
	return err
}

func (r *transaksiRepository) FindDetailBarangMasuk(barangMasukID string) ([]model.BarangMasukDetail, error) {
	var list []model.BarangMasukDetail
	query := `
		SELECT d.*, b.nama AS barang_nama, b.kode AS barang_kode, s.nama AS satuan_nama
		FROM barang_masuk_detail d
		JOIN barang b ON b.id = d.barang_id
		JOIN satuan s ON s.id = b.satuan_id
		WHERE d.barang_masuk_id = $1`
	err := r.db.Select(&list, query, barangMasukID)
	return list, err
}

// ── Barang Keluar ─────────────────────────────────────────────

func (r *transaksiRepository) GetNextSeqBarangKeluar() (int, error) {
	var seq int
	err := r.db.Get(&seq, `SELECT COUNT(*) + 1 FROM barang_keluar WHERE DATE(created_at) = CURRENT_DATE`)
	return seq, err
}

func (r *transaksiRepository) FindAllBarangKeluar(gudangID, status string) ([]model.BarangKeluar, error) {
	var list []model.BarangKeluar
	query := `
		SELECT bk.*,
		       g.nama AS gudang_nama,
		       COALESCE(v.plat_nomor,'') AS vehicle_plat,
		       COALESCE(v.driver,'') AS vehicle_driver
		FROM barang_keluar bk
		JOIN gudang g ON g.id = bk.gudang_id
		LEFT JOIN vehicles v ON v.id = bk.vehicle_id
		WHERE ($1 = '' OR bk.gudang_id::text = $1)
		  AND ($2 = '' OR bk.status = $2)
		ORDER BY bk.created_at DESC`
	err := r.db.Select(&list, query, gudangID, status)
	return list, err
}

func (r *transaksiRepository) FindBarangKeluarByID(id string) (*model.BarangKeluar, error) {
	bk := &model.BarangKeluar{}
	query := `
		SELECT bk.*,
		       g.nama AS gudang_nama,
		       COALESCE(v.plat_nomor,'') AS vehicle_plat,
		       COALESCE(v.driver,'') AS vehicle_driver
		FROM barang_keluar bk
		JOIN gudang g ON g.id = bk.gudang_id
		LEFT JOIN vehicles v ON v.id = bk.vehicle_id
		WHERE bk.id = $1`
	err := r.db.Get(bk, query, id)
	return bk, err
}

func (r *transaksiRepository) CreateBarangKeluar(bk *model.BarangKeluar) (*model.BarangKeluar, error) {
	query := `
		INSERT INTO barang_keluar (nomor, gudang_id, vehicle_id, tujuan, tanggal, catatan, total_item, total_nilai, created_by)
		VALUES (:nomor, :gudang_id, :vehicle_id, :tujuan, :tanggal, :catatan, :total_item, :total_nilai, :created_by)
		RETURNING *`
	rows, err := r.db.NamedQuery(query, bk)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	created := &model.BarangKeluar{}
	if rows.Next() {
		_ = rows.StructScan(created)
	}
	return created, nil
}

func (r *transaksiRepository) UpdateStatusBarangKeluar(id, status, confirmedBy string) error {
	_, err := r.db.Exec(`
		UPDATE barang_keluar SET status=$1, confirmed_by=$2, confirmed_at=NOW(), updated_at=NOW()
		WHERE id=$3`, status, confirmedBy, id)
	return err
}

func (r *transaksiRepository) InsertDetailBarangKeluar(d *model.BarangKeluarDetail) error {
	_, err := r.db.NamedExec(`
		INSERT INTO barang_keluar_detail (barang_keluar_id, barang_id, jumlah, harga_satuan)
		VALUES (:barang_keluar_id, :barang_id, :jumlah, :harga_satuan)`, d)
	return err
}

func (r *transaksiRepository) FindDetailBarangKeluar(barangKeluarID string) ([]model.BarangKeluarDetail, error) {
	var list []model.BarangKeluarDetail
	query := `
		SELECT d.*, b.nama AS barang_nama, b.kode AS barang_kode, s.nama AS satuan_nama
		FROM barang_keluar_detail d
		JOIN barang b ON b.id = d.barang_id
		JOIN satuan s ON s.id = b.satuan_id
		WHERE d.barang_keluar_id = $1`
	err := r.db.Select(&list, query, barangKeluarID)
	return list, err
}

// ── Mutasi Stok ───────────────────────────────────────────────

func (r *transaksiRepository) InsertMutasi(m *model.MutasiStok) error {
	_, err := r.db.NamedExec(`
		INSERT INTO mutasi_stok (barang_id, gudang_id, tipe, referensi_id, referensi_no, jumlah, stok_sebelum, stok_sesudah, created_by)
		VALUES (:barang_id, :gudang_id, :tipe, :referensi_id, :referensi_no, :jumlah, :stok_sebelum, :stok_sesudah, :created_by)`, m)
	return err
}

func (r *transaksiRepository) FindMutasiByBarang(barangID, gudangID string) ([]model.MutasiStok, error) {
	var list []model.MutasiStok
	query := `
		SELECT m.*, b.nama AS barang_nama, g.nama AS gudang_nama
		FROM mutasi_stok m
		JOIN barang b ON b.id = m.barang_id
		JOIN gudang g ON g.id = m.gudang_id
		WHERE m.barang_id = $1 AND ($2 = '' OR m.gudang_id::text = $2)
		ORDER BY m.created_at DESC`
	err := r.db.Select(&list, query, barangID, gudangID)
	return list, err
}

func (r *transaksiRepository) FindBarangKeluarHistory(f model.BarangKeluarHistoryFilter) ([]model.BarangKeluarHistoryRow, error) {
	var list []model.BarangKeluarHistoryRow

	args := []interface{}{}
	idx := 1

	query := `
    SELECT
        bk.nomor,
        bk.tanggal,
        bk.status,
        COALESCE(v.plat_nomor, '') AS plat_nomor,
        COALESCE(v.driver, '')      AS driver,
        COALESCE(b.nama, '')        AS barang_nama,
        COALESCE(k.nama, '')        AS kategori_nama,
        COALESCE(d.jumlah, 0)       AS jumlah
    FROM barang_keluar bk
    LEFT JOIN barang_keluar_detail d ON d.barang_keluar_id = bk.id
    LEFT JOIN barang b               ON b.id = d.barang_id
    LEFT JOIN vehicles v             ON v.id = bk.vehicle_id
    LEFT JOIN kategori_barang k      ON k.id = b.kategori_id
    WHERE 1=1`

	if f.PlatNomor != "" {
		query += fmt.Sprintf(" AND v.plat_nomor ILIKE $%d", idx)
		args = append(args, "%"+f.PlatNomor+"%")
		idx++
	}
	if f.Driver != "" {
		query += fmt.Sprintf(" AND v.driver ILIKE $%d", idx)
		args = append(args, "%"+f.Driver+"%")
		idx++
	}
	if f.Kategori != "" {
		query += fmt.Sprintf(" AND k.nama ILIKE $%d", idx)
		args = append(args, "%"+f.Kategori+"%")
		idx++
	}
	if f.Sparepart != "" {
		query += fmt.Sprintf(" AND b.nama ILIKE $%d", idx)
		args = append(args, "%"+f.Sparepart+"%")
		idx++
	}
	if f.QtyMin != "" {
		query += fmt.Sprintf(" AND d.jumlah >= $%d", idx)
		args = append(args, f.QtyMin)
		idx++
	}
	if f.QtyMax != "" {
		query += fmt.Sprintf(" AND d.jumlah <= $%d", idx)
		args = append(args, f.QtyMax)
		idx++
	}
	if f.TanggalDari != "" {
		query += fmt.Sprintf(" AND bk.tanggal >= $%d", idx)
		args = append(args, f.TanggalDari)
		idx++
	}
	if f.TanggalSampai != "" {
		query += fmt.Sprintf(" AND bk.tanggal <= $%d", idx)
		args = append(args, f.TanggalSampai)
		idx++
	}

	query += " ORDER BY bk.tanggal DESC, bk.nomor, b.nama"

	err := r.db.Select(&list, query, args...)
	for i := range list {
		list[i].No = i + 1
	}
	return list, err
}
