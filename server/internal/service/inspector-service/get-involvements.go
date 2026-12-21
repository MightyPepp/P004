package inspector_service

import models "p004/internal/models"

func (s *InspectorService) GetInvolvements() (involvements []models.GetInvolvementListItem, err error) {
	involvements, err = s.insRepo.GetInvolvements()

	if err != nil {
		return nil, err
	}

	return involvements, nil
}
