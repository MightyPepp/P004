package inspector_service

import models "p004/internal/models"

func (s *InspectorService) GetViolations() (violations []models.GetViolationListItem, err error) {
	violations, err = s.insRepo.GetViolations()

	if err != nil {
		return nil, err
	}

	return violations, nil
}
