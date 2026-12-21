package registry_service

func (s *RegistryService) DeleteVehicle(id int) (err error) {
	err = s.regRepo.DeleteVehicle(id)

	if err != nil {
		return err
	}

	return nil
}
