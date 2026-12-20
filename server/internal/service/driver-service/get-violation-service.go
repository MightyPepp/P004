package driver_service

import models "p004/internal/models"

func (s *DriverService) GetViolation(id int) (tv models.GetViolation, err error) {
	tv, err = s.drvRepo.GetViolation(id)

	if err != nil {
		return tv, err
	}

	return tv, nil
}
