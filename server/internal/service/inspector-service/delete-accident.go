package inspector_service

func (s *InspectorService) DeleteAccident(id int) (err error) {
	err = s.insRepo.DeleteAccident(id)

	if err != nil {
		return err
	}

	return nil
}
