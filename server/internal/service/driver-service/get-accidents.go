package driver_service

import models "p004/internal/models"

func (s *DriverService) GetDriverAccidents(id int) (accidents []models.GetDriverAccident, err error) {
	accidents, err = s.drvRepo.GetDriverAccidents(id)

	if err != nil {
		return nil, err
	}

	return accidents, nil
}
