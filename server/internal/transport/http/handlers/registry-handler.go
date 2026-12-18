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

// Для GetTrafficViolation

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

	// - Тут по идее вызывается функция сервиса
	// - Пусть она будет называться srv.GetTrafficViolation()
	// - - А сервис вызывает функцию репозитория
	// - - Пусть она будет называться repo.GetTrafficViolation()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Ответ\n"))
}

// Для GetTrafficAccident

// Для GetDriverLicense

// Для GetVehicle
