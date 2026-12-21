package rergistry_handlers

import (
	srv "p004/internal/service/registry-service"
)

type RegistryHandler struct {
	regServ *srv.RegistryService
}

func NewRegisterHandler(_drvServ *srv.RegistryService) *RegistryHandler {
	return &RegistryHandler{
		regServ: _drvServ,
	}
}
