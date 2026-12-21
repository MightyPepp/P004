package inspector_service

import models "p004/internal/models"

func (s *InspectorService) GetAccidents() (accidents []models.GetAccidentListItem, err error) {
	accidents, err = s.insRepo.GetAccidents()

	if err != nil {
		return nil, err
	}

	return accidents, nil
}
