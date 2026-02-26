package services

import (
	"errors"
	"warehouse-app/model"
	"warehouse-app/repository"
)

type GudangService interface {
	GetAll() ([]model.Gudang, error)
	GetByID(id string) (*model.Gudang, error)
	Create(req *model.CreateGudangRequest, userID string) (*model.Gudang, error)
	Update(id string, req *model.UpdateGudangRequest) (*model.Gudang, error)
	Delete(id string) error
}

type gudangService struct {
	repo repository.GudangRepository
}

func NewGudangService(repo repository.GudangRepository) GudangService {
	return &gudangService{repo: repo}
}

func (s *gudangService) GetAll() ([]model.Gudang, error) {
	return s.repo.FindAll()
}

func (s *gudangService) GetByID(id string) (*model.Gudang, error) {
	return s.repo.FindByID(id)
}

func (s *gudangService) Create(req *model.CreateGudangRequest, userID string) (*model.Gudang, error) {
	if _, err := s.repo.FindByKode(req.Kode); err == nil {
		return nil, errors.New("kode gudang sudah digunakan")
	}

	g := &model.Gudang{
		Kode:      req.Kode,
		Nama:      req.Nama,
		Alamat:    req.Alamat,
		Kota:      req.Kota,
		CreatedBy: userID,
	}
	return s.repo.Create(g)
}

func (s *gudangService) Update(id string, req *model.UpdateGudangRequest) (*model.Gudang, error) {
	existing, err := s.repo.FindByID(id)
	if err != nil {
		return nil, errors.New("gudang tidak ditemukan")
	}

	existing.Nama = req.Nama
	existing.Alamat = req.Alamat
	existing.Kota = req.Kota
	if req.IsActive != nil {
		existing.IsActive = *req.IsActive
	}
	return s.repo.Update(existing)
}

func (s *gudangService) Delete(id string) error {
	if _, err := s.repo.FindByID(id); err != nil {
		return errors.New("gudang tidak ditemukan")
	}
	return s.repo.Delete(id)
}
