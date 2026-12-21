package inspector_service

func (s *InspectorService) DeleteInvolvement(id int) (err error) {
	err = s.insRepo.DeleteInvolvement(id)

	if err != nil {
		return err
	}

	return nil
}
