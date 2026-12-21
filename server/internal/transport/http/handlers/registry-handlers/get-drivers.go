package rergistry_handlers

import (
	"encoding/json"
	"log"
	"net/http"

	dto "p004/internal/transport/http/dto"
)

func (h *RegistryHandler) GetDrivers(w http.ResponseWriter, r *http.Request) {
	var resp dto.GetDriversResponse
	defer r.Body.Close()

	var req struct{}
	_ = json.NewDecoder(r.Body).Decode(&req)

	var err error
	resp.Drivers, err = h.regServ.GetDrivers()
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Ошибка запроса к базе по get-drivers:\n"))
		w.Write([]byte(err.Error()))
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		log.Printf("Ошибка сериализации ответа get-drivers: %s", err)
	}
}
