package inspector_handlers

import (
	"encoding/json"
	"log"
	"net/http"

	dto "p004/internal/transport/http/dto"
)

func (h *InspectorHandler) GetDiagram(w http.ResponseWriter, r *http.Request) {
	var req dto.GetDiagramRequest
	var resp dto.GetDiagramResponse
	defer r.Body.Close()

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Ошибка при парсинге dto ДТП"))
		return
	}

	log.Printf("Распарсили %+v", req)

	resp.Diagram, err = h.insServ.GetDiagram(req.IdAccident)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Ошибка запроса к базе по get-diagram:\n"))
		w.Write([]byte(err.Error()))
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		log.Printf("Ошибка сериализации ответа get-diagram: %s", err)
	}
}
