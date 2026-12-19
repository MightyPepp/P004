package service

import (
	models "p004/internal/models"
	repo "p004/internal/repository"
)

type RegistryService struct {
	regRepo *repo.RegistryRepository
}

func NewRegistryService(_regRepo *repo.RegistryRepository) *RegistryService {
	return &RegistryService{
		regRepo: _regRepo,
	}
}

// Для RegisterDriver

func (s *RegistryService) RegisterDriver(drvToAdd models.DriverToAdd) (err error) {
	err = s.regRepo.RegisterDriver(drvToAdd)

	if err != nil {
		return err
	}

	return nil
}

// Для RegisterVehicle

func (s *RegistryService) RegisterVehicle(vhclToAdd models.VehicleToAdd) (err error) {
	err = s.regRepo.RegisterVehicle(vhclToAdd)

	if err != nil {
		return err
	}

	return nil
}

// Для RegisterDriverLicense

func (s *RegistryService) RegisterDriverLicense(drvrLcnsToAdd models.DriverLicenseToAdd) (err error) {
	err = s.regRepo.RegisterDriverLicense(drvrLcnsToAdd)

	if err != nil {
		return err
	}

	return nil
}

// Для RegisterDriving

func (s *RegistryService) RegisterDriving(drvngToAdd models.DrivingToAdd) (err error) {
	err = s.regRepo.RegisterDriving(drvngToAdd)

	if err != nil {
		return err
	}

	return nil
}
