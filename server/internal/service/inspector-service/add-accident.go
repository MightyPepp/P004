package inspector_service

import models "p004/internal/models"

func (s *InspectorService) AddAccident(trffcAccdnt models.AccidentToAdd) (err error) {
	err = s.insRepo.AddAccident(trffcAccdnt)

	if err != nil {
		return err
	}

	return nil
}
