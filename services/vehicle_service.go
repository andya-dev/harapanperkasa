package services

import (
	"errors"
	"time"
	"warehouse-app/model"
	"warehouse-app/repository"
)

type VehicleService interface {
	GetAll(search string) ([]model.Vehicle, error)
	GetByID(id string) (*model.Vehicle, error)
	Create(req *model.CreateVehicleRequest) (*model.Vehicle, error)
	Update(id string, req *model.UpdateVehicleRequest) (*model.Vehicle, error)
	Delete(id string) error
}

type vehicleService struct {
	repo repository.VehicleRepository
}

func NewVehicleService(repo repository.VehicleRepository) VehicleService {
	return &vehicleService{repo: repo}
}

func (s *vehicleService) GetAll(search string) ([]model.Vehicle, error) {
	return s.repo.FindAll(search)
}

func (s *vehicleService) GetByID(id string) (*model.Vehicle, error) {
	v, err := s.repo.FindByID(id)
	if err != nil {
		return nil, errors.New("vehicle tidak ditemukan")
	}
	return v, nil
}

func (s *vehicleService) Create(req *model.CreateVehicleRequest) (*model.Vehicle, error) {
	var expiry *time.Time
	if req.ExpiryDate != "" {
		t, err := time.Parse("2006-01-02", req.ExpiryDate)
		if err != nil {
			return nil, errors.New("format expiry_date tidak valid, gunakan YYYY-MM-DD")
		}
		expiry = &t
	}
	return s.repo.Create(&model.Vehicle{
		PlatNomor:  req.PlatNomor,
		Driver:     req.Driver,
		ExpiryDate: expiry,
		Remarks:    req.Remarks,
	})
}

func (s *vehicleService) Update(id string, req *model.UpdateVehicleRequest) (*model.Vehicle, error) {
	existing, err := s.repo.FindByID(id)
	if err != nil {
		return nil, errors.New("vehicle tidak ditemukan")
	}

	var expiry *time.Time
	if req.ExpiryDate != "" {
		t, err := time.Parse("2006-01-02", req.ExpiryDate)
		if err != nil {
			return nil, errors.New("format expiry_date tidak valid, gunakan YYYY-MM-DD")
		}
		expiry = &t
	}

	existing.PlatNomor = req.PlatNomor
	existing.Driver = req.Driver
	existing.ExpiryDate = expiry
	existing.Remarks = req.Remarks
	if req.IsActive != nil {
		existing.IsActive = *req.IsActive
	}
	return s.repo.Update(existing)
}

func (s *vehicleService) Delete(id string) error {
	if _, err := s.repo.FindByID(id); err != nil {
		return errors.New("vehicle tidak ditemukan")
	}
	return s.repo.Delete(id)
}
