package registry_service

import models "p004/internal/models"

func (s *RegistryService) UpdateLicense(l models.LicenseToUpdate) (err error) {
	err = s.regRepo.UpdateLicense(l)

	if err != nil {
		return err
	}

	return nil
}
