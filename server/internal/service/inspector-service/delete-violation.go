package inspector_service

func (s *InspectorService) DeleteViolation(id int) (err error) {
	err = s.insRepo.DeleteViolation(id)

	if err != nil {
		return err
	}

	return nil
}
