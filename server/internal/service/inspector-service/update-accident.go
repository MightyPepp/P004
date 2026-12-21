package inspector_service

import models "p004/internal/models"

func (s *InspectorService) UpdateAccident(a models.AccidentToUpdate) (err error) {
	err = s.insRepo.UpdateAccident(a)

	if err != nil {
		return err
	}

	return nil
}
