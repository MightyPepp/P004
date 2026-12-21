package registry_service

import models "p004/internal/models"

func (s *RegistryService) GetVehicles() (vehicles []models.GetVehicleListItem, err error) {
	vehicles, err = s.regRepo.GetVehicles()

	if err != nil {
		return nil, err
	}

	return vehicles, nil
}
