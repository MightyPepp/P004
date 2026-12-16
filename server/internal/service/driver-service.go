package service

import (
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

// Для GetTrafficAccident

// Для GetDriverLicense

// Для GetVehicle
