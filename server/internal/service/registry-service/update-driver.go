package registry_service

import models "p004/internal/models"

func (s *RegistryService) UpdateDriver(drv models.DriverToUpdate) (err error) {
	err = s.regRepo.UpdateDriver(drv)

	if err != nil {
		return err
	}

	return nil
}
