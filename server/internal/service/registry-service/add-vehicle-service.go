package registry_service

import models "p004/internal/models"

func (s *RegistryService) AddVehicle(vhclToAdd models.VehicleToAdd) (err error) {
	err = s.regRepo.AddVehicle(vhclToAdd)

	if err != nil {
		return err
	}

	return nil
}
