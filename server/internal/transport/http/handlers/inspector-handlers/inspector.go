package inspector_handlers

import (
	srv "p004/internal/service/inspector-service"
)

type InspectorHandler struct {
	insServ *srv.InspectorService
}

func NewInspectorHandler(_insServ *srv.InspectorService) *InspectorHandler {
	return &InspectorHandler{
		insServ: _insServ,
	}
}
