package inspector_service

import models "p004/internal/models"

func (s *InspectorService) AddDiagram(accdntDgrm models.AccidentDiagramToAdd) (err error) {
	err = s.insRepo.AddDiagram(accdntDgrm)

	if err != nil {
		return err
	}

	return nil
}
