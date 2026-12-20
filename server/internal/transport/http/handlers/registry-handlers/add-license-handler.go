package rergistry_handlers

import (
	"encoding/json"
	"log"
	"net/http"
	dto "p004/internal/transport/http/dto"
)

func (h *RegistryHandler) AddLicense(w http.ResponseWriter, r *http.Request) {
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

	err = h.regServ.AddLicense(req.DriverLicenseToAdd)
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
