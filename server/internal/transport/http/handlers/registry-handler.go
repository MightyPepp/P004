package handlers

import (
	"encoding/json"
	"log"
	"net/http"

	dto "p004/internal/transport/http/dto"

	srv "p004/internal/service"
)

type RegistryHandler struct {
	regServ *srv.RegistryService
}

func NewRegisterHandler(_drvServ *srv.RegistryService) *RegistryHandler {
	return &RegistryHandler{
		regServ: _drvServ,
	}
}

// Для RegisterDriver

func (h *RegistryHandler) RegisterDriver(w http.ResponseWriter, r *http.Request) {
	var req dto.RegisterDriverRequest
	defer r.Body.Close()

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Ошибка при парсинге dto водителя"))
		return
	}

	log.Printf("Распарсили %+v", req.DriverToAdd)

	err = h.regServ.RegisterDriver(req.DriverToAdd)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Ошибка запроса к базе по register-driver:\n"))
		w.Write([]byte(err.Error()))
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Ответ\n"))
}

// Для RegisterVehicle

func (h *RegistryHandler) RegisterVehicle(w http.ResponseWriter, r *http.Request) {
	var req dto.RegisterVehicleRequest
	defer r.Body.Close()

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Ошибка при парсинге dto транспорта"))
		return
	}

	log.Printf("Распарсили %+v", req.VehicleToAdd)

	err = h.regServ.RegisterVehicle(req.VehicleToAdd)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Ошибка запроса к базе по register-vehicle:\n"))
		w.Write([]byte(err.Error()))
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Ответ\n"))
}

// Для RegisterDriverLicense

func (h *RegistryHandler) RegisterDriverLicense(w http.ResponseWriter, r *http.Request) {
	var req dto.RegisterDriverLicenseRequest
	defer r.Body.Close()

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Ошибка при парсинге dto водительской лицензии"))
		return
	}

	log.Printf("Распарсили %+v", req.DriverLicenseToAdd)

	err = h.regServ.RegisterDriverLicense(req.DriverLicenseToAdd)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Ошибка запроса к базе по register-driver-license:\n"))
		w.Write([]byte(err.Error()))
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Ответ\n"))
}

// Для RegisterDriving

func (h *RegistryHandler) RegisterDriving(w http.ResponseWriter, r *http.Request) {
	var req dto.RegisterDrivingRequest
	defer r.Body.Close()

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Ошибка при парсинге dto связи вождения"))
		return
	}

	log.Printf("Распарсили %+v", req.DrivingToAdd)

	err = h.regServ.RegisterDriving(req.DrivingToAdd)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Ошибка запроса к базе по register-driving:\n"))
		w.Write([]byte(err.Error()))
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Ответ\n"))
}
