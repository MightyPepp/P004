package driver_service

import models "p004/internal/models"

func (s *DriverService) GetLicense(id int) (tv models.GetDriverLicense, err error) {
	tv, err = s.drvRepo.GetLicense(id)

	if err != nil {
		return tv, err
	}

	return tv, nil
}
