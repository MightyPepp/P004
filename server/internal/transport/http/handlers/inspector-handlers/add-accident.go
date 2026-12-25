package inspector_handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"p004/internal/middleware"
	dto "p004/internal/transport/http/dto"
)

func (h *InspectorHandler) AddAccident(w http.ResponseWriter, r *http.Request) {
	var req dto.AddAccidentRequest
	defer r.Body.Close()

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Ошибка при парсинге dto ДТП"))
		return
	}

	log.Printf("Распарсили %+v", req.Accident)

	id, err := h.insServ.AddAccident(req.Accident)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(middleware.HumanizeDBError(err)))
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]int{"IdAccident": id})
}
