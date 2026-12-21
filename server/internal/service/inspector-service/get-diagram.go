package inspector_service

import models "p004/internal/models"

func (s *InspectorService) GetDiagram(id int) (diagram models.GetDiagram, err error) {
	diagram, err = s.insRepo.GetDiagram(id)

	if err != nil {
		return diagram, err
	}

	return diagram, nil
}
