package driver_service

import models "p004/internal/models"

func (s *DriverService) GetDriverLicenses(id int) (licenses []models.GetDriverLicense, err error) {
	licenses, err = s.drvRepo.GetDriverLicenses(id)

	if err != nil {
		return nil, err
	}

	return licenses, nil
}
