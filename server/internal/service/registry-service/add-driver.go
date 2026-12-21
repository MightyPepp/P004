package registry_service

import models "p004/internal/models"

func (s *RegistryService) AddDriver(drvToAdd models.DriverToAdd) (err error) {
	err = s.regRepo.AddDriver(drvToAdd)

	if err != nil {
		return err
	}

	return nil
}
