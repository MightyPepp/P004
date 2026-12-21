package inspector_service

import models "p004/internal/models"

func (s *InspectorService) GetDiagrams() (diagrams []models.GetDiagramListItem, err error) {
	diagrams, err = s.insRepo.GetDiagrams()

	if err != nil {
		return nil, err
	}

	return diagrams, nil
}
