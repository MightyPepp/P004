package handlers

import (
	"net/http"

	dto "p004/internal/transport/http/dto"

	srv "p004/internal/service"
)

type driverHandler struct {
	drvServ *srv.DriverService
}

func NewDriverHandler(_drvServ *srv.DriverService) *driverHandler {
	return &driverHandler{
		drvServ: _drvServ,
	}
}

// Для GetTrafficViolation

func (h *driverHandler) GetTrafficViolation(w http.ResponseWriter, r *http.Request) {
	var req dto.ReqGetTrafficViolation
	var resp dto.RespGetTrafficViolation

	// - Тут по идее вызывается функция сервиса
	// - Пусть она будет называться srv.GetTrafficViolation()
	// - - А сервис вызывает функцию репозитория
	// - - Пусть она будет называться repo.GetTrafficViolation()
}

// Для GetTrafficAccident

// Для GetDriverLicense

// Для GetVehicle
