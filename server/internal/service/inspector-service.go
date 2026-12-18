package service

import (
	models "p004/internal/models"
	repo "p004/internal/repository"
)

type InspectorService struct {
	insRepo *repo.InspectorRepository
}

func NewInspectorService(_insRepo *repo.InspectorRepository) *InspectorService {
	return &InspectorService{
		insRepo: _insRepo,
	}
}

// Для RegisterTrafficViolation

func (s *InspectorService) RegisterTrafficViolation(trffcVltn models.RegisterTrafficViolation) (err error) {
	err = s.insRepo.RegisterTrafficViolation(trffcVltn)

	if err != nil {
		return err
	}

	return nil
}

// Для ___

// Для ___

// Для ___
