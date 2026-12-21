package registry_service

import models "p004/internal/models"

func (s *RegistryService) GetDrivings() (drivings []models.GetDrivingListItem, err error) {
	drivings, err = s.regRepo.GetDrivings()

	if err != nil {
		return nil, err
	}

	return drivings, nil
}
