package inspector_handlers

import (
	"encoding/json"
	"log"
	"net/http"

	"p004/internal/middleware"
	dto "p004/internal/transport/http/dto"
)

func (h *InspectorHandler) GetAccidents(w http.ResponseWriter, r *http.Request) {
	var resp dto.GetAccidentsResponse
	defer r.Body.Close()

	var req struct{}
	_ = json.NewDecoder(r.Body).Decode(&req)

	var err error
	resp.Accidents, err = h.insServ.GetAccidents()
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(middleware.HumanizeDBError(err)))
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		log.Printf("Ошибка сериализации ответа get-accidents: %s", err)
	}
}
