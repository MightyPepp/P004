package registry_service

func (s *RegistryService) DeleteLicense(id int) (err error) {
	err = s.regRepo.DeleteLicense(id)

	if err != nil {
		return err
	}

	return nil
}
