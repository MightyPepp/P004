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

// Для RegisterTrafficAccident

func (s *InspectorService) RegisterTrafficAccident(trffcAccdnt models.TrafficAccidentToAdd) (err error) {
	err = s.insRepo.RegisterTrafficAccident(trffcAccdnt)

	if err != nil {
		return err
	}

	return nil
}

// Для RegisterAccidentDiagram

func (s *InspectorService) RegisterAccidentDiagram(accdntDgrm models.AccidentDiagramToAdd) (err error) {
	err = s.insRepo.RegisterAccidentDiagram(accdntDgrm)

	if err != nil {
		return err
	}

	return nil
}

// Для RegisterAccidentInvolvement

func (s *InspectorService) RegisterAccidentInvolvement(accdntInvlvmnt models.AccidentInvolvementToAdd) (err error) {
	err = s.insRepo.RegisterAccidentInvolvement(accdntInvlvmnt)

	if err != nil {
		return err
	}

	return nil
}
