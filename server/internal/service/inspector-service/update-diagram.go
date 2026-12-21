package inspector_service

import models "p004/internal/models"

func (s *InspectorService) UpdateDiagram(d models.DiagramToUpdate) (err error) {
	err = s.insRepo.UpdateDiagram(d)

	if err != nil {
		return err
	}

	return nil
}
