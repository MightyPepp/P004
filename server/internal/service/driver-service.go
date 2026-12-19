package service

import (
	models "p004/internal/models"
	repo "p004/internal/repository"
)

type DriverService struct {
	drvRepo *repo.DriverRepository
}

func NewDriverService(_drvRepo *repo.DriverRepository) *DriverService {
	return &DriverService{
		drvRepo: _drvRepo,
	}
}

// Для GetTrafficViolation

func (s *DriverService) GetTrafficViolation(id models.TrafficViolationId) (tv models.GetTrafficViolation, err error) {
	tv, err = s.drvRepo.GetTrafficViolation(id)

	if err != nil {
		return tv, err
	}

	return tv, nil
}

// Для GetTrafficAccident

func (s *DriverService) GetTrafficAccident(id int) (tv models.GetTrafficAccident, err error) {
	tv, err = s.drvRepo.GetTrafficAccident(id)

	if err != nil {
		return tv, err
	}

	return tv, nil
}

// Для GetDriverLicense

func (s *DriverService) GetDriverLicense(id int) (tv models.GetDriverLicense, err error) {
	tv, err = s.drvRepo.GetDriverLicense(id)

	if err != nil {
		return tv, err
	}

	return tv, nil
}

// Для GetVehicle

func (s *DriverService) GetVehicle(id int) (tv models.GetVehicle, err error) {
	tv, err = s.drvRepo.GetVehicle(id)

	if err != nil {
		return tv, err
	}

	return tv, nil
}
