package inspector_service

import models "p004/internal/models"

func (s *InspectorService) AddViolation(trffcVltn models.ViolationToAdd) (err error) {
	err = s.insRepo.AddViolation(trffcVltn)

	if err != nil {
		return err
	}

	return nil
}
