package inspector_service

import models "p004/internal/models"

func (s *InspectorService) UpdateViolation(v models.ViolationToUpdate) (err error) {
	err = s.insRepo.UpdateViolation(v)

	if err != nil {
		return err
	}

	return nil
}
