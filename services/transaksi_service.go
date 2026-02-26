package services

import (
	"errors"
	"fmt"
	"time"
	"warehouse-app/model"
	"warehouse-app/repository"
	"warehouse-app/utils"
)

type TransaksiService interface {
	// Supplier
	GetAllSupplier() ([]model.Supplier, error)
	GetSupplierByID(id string) (*model.Supplier, error)
	CreateSupplier(req *model.CreateSupplierRequest) (*model.Supplier, error)

	// Barang Masuk
	GetAllBarangMasuk(gudangID, status string) ([]model.BarangMasuk, error)
	GetBarangMasukByID(id string) (*model.BarangMasuk, error)
	CreateBarangMasuk(req *model.CreateBarangMasukRequest, userID string) (*model.BarangMasuk, error)
	KonfirmasiBarangMasuk(id, userID string) error
	BatalBarangMasuk(id, userID string) error

	// Barang Keluar
	GetAllBarangKeluar(gudangID, status string) ([]model.BarangKeluar, error)
	GetBarangKeluarByID(id string) (*model.BarangKeluar, error)
	CreateBarangKeluar(req *model.CreateBarangKeluarRequest, userID string) (*model.BarangKeluar, error)
	KonfirmasiBarangKeluar(id, userID string) error
	BatalBarangKeluar(id, userID string) error

	// Mutasi
	GetMutasiStok(barangID, gudangID string) ([]model.MutasiStok, error)
	GetBarangKeluarHistory(f model.BarangKeluarHistoryFilter) ([]model.BarangKeluarHistoryRow, error)
}

type transaksiService struct {
	repo         repository.TransaksiRepository
	barangRepo   repository.BarangRepository
	notifService NotificationService
}

func NewTransaksiService(
	repo repository.TransaksiRepository,
	barangRepo repository.BarangRepository,
	notifService NotificationService,
) TransaksiService {
	return &transaksiService{
		repo:         repo,
		barangRepo:   barangRepo,
		notifService: notifService,
	}
}

// ── Supplier ──────────────────────────────────────────────────

func (s *transaksiService) GetAllSupplier() ([]model.Supplier, error) {
	return s.repo.FindAllSupplier()
}

func (s *transaksiService) GetSupplierByID(id string) (*model.Supplier, error) {
	return s.repo.FindSupplierByID(id)
}

func (s *transaksiService) CreateSupplier(req *model.CreateSupplierRequest) (*model.Supplier, error) {
	sup := &model.Supplier{
		Kode:    req.Kode,
		Nama:    req.Nama,
		Telepon: req.Telepon,
		Email:   req.Email,
		Alamat:  req.Alamat,
	}
	return s.repo.CreateSupplier(sup)
}

// ── Barang Masuk ──────────────────────────────────────────────

func (s *transaksiService) GetAllBarangMasuk(gudangID, status string) ([]model.BarangMasuk, error) {
	return s.repo.FindAllBarangMasuk(gudangID, status)
}

func (s *transaksiService) GetBarangMasukByID(id string) (*model.BarangMasuk, error) {
	bm, err := s.repo.FindBarangMasukByID(id)
	if err != nil {
		return nil, err
	}
	bm.Detail, err = s.repo.FindDetailBarangMasuk(id)
	return bm, err
}

func (s *transaksiService) CreateBarangMasuk(req *model.CreateBarangMasukRequest, userID string) (*model.BarangMasuk, error) {
	tanggal, err := time.Parse("2006-01-02", req.Tanggal)
	if err != nil {
		return nil, errors.New("format tanggal tidak valid, gunakan YYYY-MM-DD")
	}

	seq, _ := s.repo.GetNextSeqBarangMasuk()
	nomor := utils.GenerateNomor("BM", seq)

	var totalItem int
	var totalNilai float64
	for _, d := range req.Detail {
		totalItem += d.Jumlah
		totalNilai += float64(d.Jumlah) * d.HargaSatuan
	}

	bm := &model.BarangMasuk{
		Nomor:      nomor,
		GudangID:   req.GudangID,
		SupplierID: req.SupplierID,
		VehicleID:  req.VehicleID,
		Tanggal:    tanggal,
		Catatan:    req.Catatan,
		TotalItem:  totalItem,
		TotalNilai: totalNilai,
		Status:     "draft",
		CreatedBy:  userID,
	}

	created, err := s.repo.CreateBarangMasuk(bm)
	if err != nil {
		return nil, err
	}

	for _, d := range req.Detail {
		detail := &model.BarangMasukDetail{
			BarangMasukID: created.ID,
			BarangID:      d.BarangID,
			Jumlah:        d.Jumlah,
			HargaSatuan:   d.HargaSatuan,
		}
		if err := s.repo.InsertDetailBarangMasuk(detail); err != nil {
			return nil, fmt.Errorf("gagal insert detail: %w", err)
		}
	}

	created.Detail, _ = s.repo.FindDetailBarangMasuk(created.ID)

	// CASE 1: Notify semua Head Warehouse ada barang masuk baru
	go s.notifService.NotifyBarangMasukBaru(userID, map[string]interface{}{
		"id":          created.ID,
		"nomor":       created.Nomor,
		"gudang_id":   created.GudangID,
		"total_item":  created.TotalItem,
		"total_nilai": created.TotalNilai,
	})

	return created, nil
}

func (s *transaksiService) KonfirmasiBarangMasuk(id, userID string) error {
	bm, err := s.repo.FindBarangMasukByID(id)
	if err != nil {
		return errors.New("transaksi tidak ditemukan")
	}
	if bm.Status != "draft" {
		return errors.New("hanya transaksi berstatus draft yang bisa dikonfirmasi")
	}

	details, err := s.repo.FindDetailBarangMasuk(id)
	if err != nil {
		return err
	}

	for _, d := range details {
		sebelum, _ := s.barangRepo.GetCurrentStok(d.BarangID, bm.GudangID)
		if _, err := s.barangRepo.UpsertStok(d.BarangID, bm.GudangID, d.Jumlah); err != nil {
			return fmt.Errorf("gagal update stok barang %s: %w", d.BarangID, err)
		}
		_ = s.repo.InsertMutasi(&model.MutasiStok{
			BarangID:    d.BarangID,
			GudangID:    bm.GudangID,
			Tipe:        "masuk",
			ReferensiNo: bm.Nomor,
			Jumlah:      d.Jumlah,
			StokSebelum: sebelum,
			StokSesudah: sebelum + d.Jumlah,
			CreatedBy:   userID,
		})
	}

	if err := s.repo.UpdateStatusBarangMasuk(id, "confirmed", userID); err != nil {
		return err
	}

	// CASE 2: Notify Admin Gudang yang buat transaksi ini
	go s.notifService.NotifyKonfirmasiMasuk(userID, bm.CreatedBy, map[string]interface{}{
		"id":    bm.ID,
		"nomor": bm.Nomor,
	})

	return nil
}

func (s *transaksiService) BatalBarangMasuk(id, userID string) error {
	bm, err := s.repo.FindBarangMasukByID(id)
	if err != nil {
		return errors.New("transaksi tidak ditemukan")
	}
	if bm.Status != "draft" {
		return errors.New("hanya transaksi berstatus draft yang bisa dibatalkan")
	}

	if err := s.repo.UpdateStatusBarangMasuk(id, "cancelled", userID); err != nil {
		return err
	}

	// CASE 2: Notify Admin Gudang yang buat bahwa transaksinya dibatalkan
	go s.notifService.NotifyBatalMasuk(userID, bm.CreatedBy, map[string]interface{}{
		"id":    bm.ID,
		"nomor": bm.Nomor,
	})

	return nil
}

// ── Barang Keluar ─────────────────────────────────────────────

func (s *transaksiService) GetAllBarangKeluar(gudangID, status string) ([]model.BarangKeluar, error) {
	return s.repo.FindAllBarangKeluar(gudangID, status)
}

func (s *transaksiService) GetBarangKeluarByID(id string) (*model.BarangKeluar, error) {
	bk, err := s.repo.FindBarangKeluarByID(id)
	if err != nil {
		return nil, err
	}
	bk.Detail, err = s.repo.FindDetailBarangKeluar(id)
	return bk, err
}

func (s *transaksiService) CreateBarangKeluar(req *model.CreateBarangKeluarRequest, userID string) (*model.BarangKeluar, error) {
	tanggal, err := time.Parse("2006-01-02", req.Tanggal)
	if err != nil {
		return nil, errors.New("format tanggal tidak valid, gunakan YYYY-MM-DD")
	}

	// Validasi stok tersedia sebelum buat transaksi
	for _, d := range req.Detail {
		stok, _ := s.barangRepo.GetCurrentStok(d.BarangID, req.GudangID)
		if stok < d.Jumlah {
			return nil, fmt.Errorf("stok barang %s tidak mencukupi (tersedia: %d, diminta: %d)", d.BarangID, stok, d.Jumlah)
		}
	}

	seq, _ := s.repo.GetNextSeqBarangKeluar()
	nomor := utils.GenerateNomor("BK", seq)

	var totalItem int
	var totalNilai float64
	for _, d := range req.Detail {
		totalItem += d.Jumlah
		totalNilai += float64(d.Jumlah) * d.HargaSatuan
	}

	bk := &model.BarangKeluar{
		Nomor:      nomor,
		GudangID:   req.GudangID,
		VehicleID:  req.VehicleID,
		Tujuan:     req.Tujuan,
		Tanggal:    tanggal,
		Catatan:    req.Catatan,
		TotalItem:  totalItem,
		TotalNilai: totalNilai,
		Status:     "draft",
		CreatedBy:  userID,
	}

	created, err := s.repo.CreateBarangKeluar(bk)
	if err != nil {
		return nil, err
	}

	for _, d := range req.Detail {
		detail := &model.BarangKeluarDetail{
			BarangKeluarID: created.ID,
			BarangID:       d.BarangID,
			Jumlah:         d.Jumlah,
			HargaSatuan:    d.HargaSatuan,
		}
		if err := s.repo.InsertDetailBarangKeluar(detail); err != nil {
			return nil, fmt.Errorf("gagal insert detail: %w", err)
		}
	}

	created.Detail, _ = s.repo.FindDetailBarangKeluar(created.ID)

	// CASE 1: Notify semua Head Warehouse ada barang keluar baru
	go s.notifService.NotifyBarangKeluarBaru(userID, map[string]interface{}{
		"id":          created.ID,
		"nomor":       created.Nomor,
		"gudang_id":   created.GudangID,
		"tujuan":      created.Tujuan,
		"total_item":  created.TotalItem,
		"total_nilai": created.TotalNilai,
	})

	return created, nil
}

func (s *transaksiService) KonfirmasiBarangKeluar(id, userID string) error {
	bk, err := s.repo.FindBarangKeluarByID(id)
	if err != nil {
		return errors.New("transaksi tidak ditemukan")
	}
	if bk.Status != "draft" {
		return errors.New("hanya transaksi berstatus draft yang bisa dikonfirmasi")
	}

	details, err := s.repo.FindDetailBarangKeluar(id)
	if err != nil {
		return err
	}

	// Final stock check sebelum konfirmasi
	for _, d := range details {
		stok, _ := s.barangRepo.GetCurrentStok(d.BarangID, bk.GudangID)
		if stok < d.Jumlah {
			return fmt.Errorf("stok tidak mencukupi untuk barang %s (tersedia: %d)", d.BarangNama, stok)
		}
	}

	// Update stok & catat mutasi
	for _, d := range details {
		sebelum, _ := s.barangRepo.GetCurrentStok(d.BarangID, bk.GudangID)
		if _, err := s.barangRepo.UpsertStok(d.BarangID, bk.GudangID, -d.Jumlah); err != nil {
			return fmt.Errorf("gagal update stok: %w", err)
		}
		_ = s.repo.InsertMutasi(&model.MutasiStok{
			BarangID:    d.BarangID,
			GudangID:    bk.GudangID,
			Tipe:        "keluar",
			ReferensiNo: bk.Nomor,
			Jumlah:      -d.Jumlah,
			StokSebelum: sebelum,
			StokSesudah: sebelum - d.Jumlah,
			CreatedBy:   userID,
		})
	}

	if err := s.repo.UpdateStatusBarangKeluar(id, "confirmed", userID); err != nil {
		return err
	}

	// CASE 2: Notify Admin Gudang yang buat transaksi ini
	go s.notifService.NotifyKonfirmasiKeluar(userID, bk.CreatedBy, map[string]interface{}{
		"id":    bk.ID,
		"nomor": bk.Nomor,
	})

	// CASE 3: Cek stok minimum setelah stok dikurangi
	go func() {
		for _, d := range details {
			stokNow, err := s.barangRepo.GetCurrentStok(d.BarangID, bk.GudangID)
			if err != nil {
				continue
			}
			barang, err := s.barangRepo.FindByID(d.BarangID)
			if err != nil {
				continue
			}
			if stokNow <= barang.StokMinimum {
				s.notifService.NotifyStokRendah(
					d.BarangID,
					d.BarangNama,
					stokNow,
					barang.StokMinimum,
				)
			}
		}
	}()

	return nil
}

func (s *transaksiService) BatalBarangKeluar(id, userID string) error {
	bk, err := s.repo.FindBarangKeluarByID(id)
	if err != nil {
		return errors.New("transaksi tidak ditemukan")
	}
	if bk.Status != "draft" {
		return errors.New("hanya transaksi berstatus draft yang bisa dibatalkan")
	}

	if err := s.repo.UpdateStatusBarangKeluar(id, "cancelled", userID); err != nil {
		return err
	}

	// CASE 2: Notify Admin Gudang yang buat bahwa transaksinya dibatalkan
	go s.notifService.NotifyBatalKeluar(userID, bk.CreatedBy, map[string]interface{}{
		"id":    bk.ID,
		"nomor": bk.Nomor,
	})

	return nil
}

// ── Mutasi ────────────────────────────────────────────────────

func (s *transaksiService) GetMutasiStok(barangID, gudangID string) ([]model.MutasiStok, error) {
	return s.repo.FindMutasiByBarang(barangID, gudangID)
}

func (s *transaksiService) GetBarangKeluarHistory(f model.BarangKeluarHistoryFilter) ([]model.BarangKeluarHistoryRow, error) {
	return s.repo.FindBarangKeluarHistory(f)
}
