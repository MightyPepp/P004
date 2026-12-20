package driver_service

import models "p004/internal/models"

func (s *DriverService) GetAccident(id int) (tv models.GetTrafficAccident, err error) {
	tv, err = s.drvRepo.GetAccident(id)

	if err != nil {
		return tv, err
	}

	return tv, nil
}
