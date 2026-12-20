package registry_service

import (
	repo "p004/internal/repository/registry-repository"
)

type RegistryService struct {
	regRepo *repo.RegistryRepository
}

func NewRegistryService(_regRepo *repo.RegistryRepository) *RegistryService {
	return &RegistryService{
		regRepo: _regRepo,
	}
}
