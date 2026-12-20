package driver_service

import (
	repo "p004/internal/repository/driver-repository"
)

type DriverService struct {
	drvRepo *repo.DriverRepository
}

func NewDriverService(_drvRepo *repo.DriverRepository) *DriverService {
	return &DriverService{
		drvRepo: _drvRepo,
	}
}
