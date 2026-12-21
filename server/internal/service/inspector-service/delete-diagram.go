package inspector_service

func (s *InspectorService) DeleteDiagram(id int) (err error) {
	err = s.insRepo.DeleteDiagram(id)

	if err != nil {
		return err
	}

	return nil
}
