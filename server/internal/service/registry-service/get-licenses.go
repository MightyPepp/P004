package registry_service

import models "p004/internal/models"

func (s *RegistryService) GetLicenses() (licenses []models.GetLicenseListItem, err error) {
	licenses, err = s.regRepo.GetLicenses()

	if err != nil {
		return nil, err
	}

	return licenses, nil
}
