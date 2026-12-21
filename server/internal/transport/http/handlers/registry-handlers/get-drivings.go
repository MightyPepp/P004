package rergistry_handlers

import (
	"encoding/json"
	"log"
	"net/http"

	dto "p004/internal/transport/http/dto"
)

func (h *RegistryHandler) GetDrivings(w http.ResponseWriter, r *http.Request) {
	var resp dto.GetDrivingsResponse
	defer r.Body.Close()

	var req struct{}
	_ = json.NewDecoder(r.Body).Decode(&req)

	var err error
	resp.Drivings, err = h.regServ.GetDrivings()
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Ошибка запроса к базе по get-drivings:\n"))
		w.Write([]byte(err.Error()))
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		log.Printf("Ошибка сериализации ответа get-drivings: %s", err)
	}
}
