package registry_service

import models "p004/internal/models"

func (s *RegistryService) AddDriving(drvngToAdd models.DrivingToAdd) (err error) {
	err = s.regRepo.AddDriving(drvngToAdd)

	if err != nil {
		return err
	}

	return nil
}
