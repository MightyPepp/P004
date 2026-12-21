package driver_service

import models "p004/internal/models"

func (s *DriverService) GetVehicle(id int) (tv models.GetVehicle, err error) {
	tv, err = s.drvRepo.GetVehicle(id)

	if err != nil {
		return tv, err
	}

	return tv, nil
}
