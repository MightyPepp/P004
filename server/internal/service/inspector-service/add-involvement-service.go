package inspector_service

import models "p004/internal/models"

func (s *InspectorService) AddInvolvement(accdntInvlvmnt models.AccidentInvolvementToAdd) (err error) {
	err = s.insRepo.AddInvolvement(accdntInvlvmnt)

	if err != nil {
		return err
	}

	return nil
}
