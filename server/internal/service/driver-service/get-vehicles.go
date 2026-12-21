package driver_service

import models "p004/internal/models"

func (s *DriverService) GetDriverVehicles(id int) (vehicles []models.GetDriverVehicle, err error) {
	vehicles, err = s.drvRepo.GetDriverVehicles(id)

	if err != nil {
		return nil, err
	}

	return vehicles, nil
}
