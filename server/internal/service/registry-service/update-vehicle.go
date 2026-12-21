package registry_service

import models "p004/internal/models"

func (s *RegistryService) UpdateVehicle(v models.VehicleToUpdate) (err error) {
	err = s.regRepo.UpdateVehicle(v)

	if err != nil {
		return err
	}

	return nil
}
