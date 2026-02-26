package services

import (
	"errors"
	"warehouse-app/model"
	"warehouse-app/repository"
)

type BarangService interface {
	GetAll(search string) ([]model.Barang, error)
	GetByID(id string) (*model.Barang, error)
	Create(req *model.CreateBarangRequest, userID string) (*model.Barang, error)
	Update(id string, req *model.UpdateBarangRequest) (*model.Barang, error)
	Delete(id string) error

	// Kategori & Satuan
	GetAllKategori() ([]model.KategoriBarang, error)
	CreateKategori(req *model.CreateKategoriRequest) (*model.KategoriBarang, error)
	GetAllSatuan() ([]model.Satuan, error)

	// Stok
	GetStokByGudang(gudangID string) ([]model.Stok, error)
	GetStokByBarang(barangID string) ([]model.Stok, error)
	TambahStok(req *model.TambahStokRequest, userID string) (*model.Stok, error)
}

type barangService struct {
	repo          repository.BarangRepository
	transaksiRepo repository.TransaksiRepository
}

func NewBarangService(repo repository.BarangRepository, transaksiRepo repository.TransaksiRepository) BarangService {
	return &barangService{repo: repo, transaksiRepo: transaksiRepo}
}

func (s *barangService) GetAll(search string) ([]model.Barang, error) {
	return s.repo.FindAll(search)
}

func (s *barangService) GetByID(id string) (*model.Barang, error) {
	return s.repo.FindByID(id)
}

func (s *barangService) Create(req *model.CreateBarangRequest, userID string) (*model.Barang, error) {
	if _, err := s.repo.FindByKode(req.Kode); err == nil {
		return nil, errors.New("kode barang sudah digunakan")
	}

	b := &model.Barang{
		Kode:        req.Kode,
		Nama:        req.Nama,
		Deskripsi:   req.Deskripsi,
		KategoriID:  req.KategoriID,
		SatuanID:    req.SatuanID,
		HargaBeli:   req.HargaBeli,
		HargaJual:   req.HargaJual,
		StokMinimum: req.StokMinimum,
		CreatedBy:   userID,
		ImageUrl:    &req.ImageUrl,
	}
	return s.repo.Create(b)
}

func (s *barangService) Update(id string, req *model.UpdateBarangRequest) (*model.Barang, error) {
	existing, err := s.repo.FindByID(id)
	if err != nil {
		return nil, errors.New("barang tidak ditemukan")
	}

	existing.Nama = req.Nama
	existing.Deskripsi = req.Deskripsi
	existing.KategoriID = req.KategoriID
	existing.SatuanID = req.SatuanID
	existing.HargaBeli = req.HargaBeli
	existing.HargaJual = req.HargaJual
	existing.StokMinimum = req.StokMinimum
	existing.ImageUrl = &req.ImageUrl
	if req.IsActive != nil {
		existing.IsActive = *req.IsActive
	}
	return s.repo.Update(existing)
}

func (s *barangService) Delete(id string) error {
	if _, err := s.repo.FindByID(id); err != nil {
		return errors.New("barang tidak ditemukan")
	}
	return s.repo.Delete(id)
}

func (s *barangService) GetAllKategori() ([]model.KategoriBarang, error) {
	return s.repo.FindAllKategori()
}

func (s *barangService) CreateKategori(req *model.CreateKategoriRequest) (*model.KategoriBarang, error) {
	return s.repo.CreateKategori(req.Nama)
}

func (s *barangService) GetAllSatuan() ([]model.Satuan, error) {
	return s.repo.FindAllSatuan()
}

func (s *barangService) GetStokByGudang(gudangID string) ([]model.Stok, error) {
	return s.repo.FindStokByGudang(gudangID)
}

func (s *barangService) GetStokByBarang(barangID string) ([]model.Stok, error) {
	return s.repo.FindStokByBarang(barangID)
}

// TambahStok — manual stock adjustment (e.g. initial stock entry)
func (s *barangService) TambahStok(req *model.TambahStokRequest, userID string) (*model.Stok, error) {
	sebelum, err := s.repo.GetCurrentStok(req.BarangID, req.GudangID)
	if err != nil {
		return nil, err
	}

	stok, err := s.repo.UpsertStok(req.BarangID, req.GudangID, req.Jumlah)
	if err != nil {
		return nil, err
	}

	// Log mutasi
	_ = s.transaksiRepo.InsertMutasi(&model.MutasiStok{
		BarangID:    req.BarangID,
		GudangID:    req.GudangID,
		Tipe:        "masuk",
		ReferensiNo: "MANUAL",
		Jumlah:      req.Jumlah,
		StokSebelum: sebelum,
		StokSesudah: sebelum + req.Jumlah,
		CreatedBy:   userID,
	})

	return stok, nil
}
