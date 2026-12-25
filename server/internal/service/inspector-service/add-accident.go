package inspector_service

import models "p004/internal/models"

func (s *InspectorService) AddAccident(trffcAccdnt models.AccidentToAdd) (id int, err error) {
	id, err = s.insRepo.AddAccident(trffcAccdnt)

	if err != nil {
		return -1, err
	}

	return id, nil
}
