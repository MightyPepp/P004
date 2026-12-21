package driver_handlers

import (
	"encoding/json"
	"log"
	"net/http"

	dto "p004/internal/transport/http/dto"
)

func (h *DriverHandler) GetViolations(w http.ResponseWriter, r *http.Request) {
	var req dto.GetDriverViolationsRequest
	var resp dto.GetDriverViolationsResponse
	defer r.Body.Close()

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Ошибка при парсинге dto водителя"))
		return
	}

	log.Printf("Распарсили %+v", req)

	resp.Violations, err = h.drvServ.GetViolations(req.IdDriver)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Ошибка запроса к базе по get-driver-violations:\n"))
		w.Write([]byte(err.Error()))
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		log.Printf("Ошибка сериализации ответа get-driver-violations: %s", err)
	}
}
