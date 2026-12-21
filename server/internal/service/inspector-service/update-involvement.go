package inspector_service

import models "p004/internal/models"

func (s *InspectorService) UpdateInvolvement(i models.InvolvementToUpdate) (err error) {
	err = s.insRepo.UpdateInvolvement(i)

	if err != nil {
		return err
	}

	return nil
}
