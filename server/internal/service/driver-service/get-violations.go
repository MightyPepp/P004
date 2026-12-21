package driver_service

import models "p004/internal/models"

func (s *DriverService) GetViolations(id int) (violations []models.GetDriverViolation, err error) {
	violations, err = s.drvRepo.GetViolations(id)

	if err != nil {
		return nil, err
	}

	return violations, nil
}
