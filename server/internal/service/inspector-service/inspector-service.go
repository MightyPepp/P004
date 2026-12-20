package inspector_service

import (
	repo "p004/internal/repository/inspector-repository"
)

type InspectorService struct {
	insRepo *repo.InspectorRepository
}

func NewInspectorService(_insRepo *repo.InspectorRepository) *InspectorService {
	return &InspectorService{
		insRepo: _insRepo,
	}
}
