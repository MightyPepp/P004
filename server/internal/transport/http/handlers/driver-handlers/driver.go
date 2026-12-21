package driver_handlers

import (
	srv "p004/internal/service/driver-service"
)

type DriverHandler struct {
	drvServ *srv.DriverService
}

func NewDriverHandler(_drvServ *srv.DriverService) *DriverHandler {
	return &DriverHandler{
		drvServ: _drvServ,
	}
}
