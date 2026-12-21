package registry_service

func (s *RegistryService) DeleteDriver(id int) (err error) {
	err = s.regRepo.DeleteDriver(id)

	if err != nil {
		return err
	}

	return nil
}
