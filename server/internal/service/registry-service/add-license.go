package registry_service

import models "p004/internal/models"

func (s *RegistryService) AddLicense(drvrLcnsToAdd models.LicenseToAdd) (err error) {
	err = s.regRepo.AddLicense(drvrLcnsToAdd)

	if err != nil {
		return err
	}

	return nil
}
