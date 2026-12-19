package handlers

import (
	"encoding/json"
	"net/http"

	dto "p004/internal/transport/http/dto"

	srv "p004/internal/service"
)

type DriverHandler struct {
	drvServ *srv.DriverService
}

func NewDriverHandler(_drvServ *srv.DriverService) *DriverHandler {
	return &DriverHandler{
		drvServ: _drvServ,
	}
}

// Для GetTrafficViolation

func (h *DriverHandler) GetTrafficViolation(w http.ResponseWriter, r *http.Request) {
	var req dto.GetTrafficViolationByTrafficViolationIdIdRequest
	var resp dto.GetTrafficViolationByTrafficViolationIdIdResponse
	defer r.Body.Close()

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Ошибка при парсинге id водителя"))
		return
	}

	resp.TrafficViolation, err = h.drvServ.GetTrafficViolation(req.TrafficViolationId)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Ошибка запроса к базе по get-traffic-violation:\n"))
		w.Write([]byte(err.Error()))
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte("Ответ\n"))
	w.Write([]byte(resp.TrafficViolation.ViolationLocation))
	w.Write([]byte("\n"))
	w.Write([]byte(resp.TrafficViolation.ViolationType))
	w.Write([]byte("\n"))
	w.Write([]byte(resp.TrafficViolation.DriverFIO))
	w.Write([]byte("\n"))
	w.Write([]byte(resp.TrafficViolation.VehicleLicensePlate))
	w.Write([]byte("\n"))
}

// Для GetTrafficAccident

func (h *DriverHandler) GetTrafficAccident(w http.ResponseWriter, r *http.Request) {
	var req dto.GetTrafficAccidentByTrafficAccidentIdRequest
	var resp dto.GetTrafficAccidentByTrafficAccidentIdResponse
	defer r.Body.Close()

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Ошибка при парсинге id ДТП"))
		return
	}

	resp.TrafficAccident, err = h.drvServ.GetTrafficAccident(req.IdAccident)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Ошибка запроса к базе по get-traffic-accident:\n"))
		w.Write([]byte(err.Error()))
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte("Ответ\n"))
	w.Write([]byte("\n"))
	w.Write([]byte(resp.TrafficAccident.AccidentLocation))
	w.Write([]byte("\n"))
	w.Write([]byte(resp.TrafficAccident.AccidentDescription))
	w.Write([]byte("\n"))
}

// Для GetDriverLicense

func (h *DriverHandler) GetDriverLicense(w http.ResponseWriter, r *http.Request) {
	var req dto.GetDriverLicenseByDriverLicenseIdRequest
	var resp dto.GetDriverLicenseByDriverLicenseIdResponse
	defer r.Body.Close()

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Ошибка при парсинге id ВУ"))
		return
	}

	resp.DriverLicense, err = h.drvServ.GetDriverLicense(req.IdDriverLicense)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Ошибка запроса к базе по get-driver-license:\n"))
		w.Write([]byte(err.Error()))
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte("Ответ\n"))
	w.Write([]byte(resp.DriverLicense.Category))
	w.Write([]byte("\n"))
}

// Для GetVehicle

func (h *DriverHandler) GetVehicle(w http.ResponseWriter, r *http.Request) {
	var req dto.GetVehicleByVehicleIdRequest
	var resp dto.GetVehicleByVehicleIdResponse
	defer r.Body.Close()

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Ошибка при парсинге id ТС"))
		return
	}

	resp.Vehicle, err = h.drvServ.GetVehicle(req.VehicleId)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Ошибка запроса к базе по get-vehicle:\n"))
		w.Write([]byte(err.Error()))
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte("Ответ\n"))
	w.Write([]byte(resp.Vehicle.LicensePlate))
	w.Write([]byte("\n"))
	w.Write([]byte(resp.Vehicle.VIN))
	w.Write([]byte("\n"))
	w.Write([]byte(resp.Vehicle.Mark))
	w.Write([]byte("\n"))
	w.Write([]byte(resp.Vehicle.Model))
	w.Write([]byte("\n"))
	w.Write([]byte(resp.Vehicle.Color))
	w.Write([]byte("\n"))
}
