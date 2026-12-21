package inspector_service

import models "p004/internal/models"

func (s *InspectorService) GetParticipants(id int) (participants []models.GetParticipant, err error) {
	participants, err = s.insRepo.GetParticipants(id)

	if err != nil {
		return nil, err
	}

	return participants, nil
}
