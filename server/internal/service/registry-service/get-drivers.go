package registry_service

import models "p004/internal/models"

func (s *RegistryService) GetDrivers() (drivers []models.GetDriverListItem, err error) {
	drivers, err = s.regRepo.GetDrivers()

	if err != nil {
		return nil, err
	}

	return drivers, nil
}
