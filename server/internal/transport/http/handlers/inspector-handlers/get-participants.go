package inspector_handlers

import (
	"encoding/json"
	"log"
	"net/http"

	dto "p004/internal/transport/http/dto"
)

func (h *InspectorHandler) GetParticipants(w http.ResponseWriter, r *http.Request) {
	var req dto.GetParticipantsRequest
	var resp dto.GetParticipantsResponse
	defer r.Body.Close()

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Ошибка при парсинге dto ДТП"))
		return
	}

	log.Printf("Распарсили %+v", req)

	resp.Participants, err = h.insServ.GetParticipants(req.IdAccident)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Ошибка запроса к базе по get-participants:\n"))
		w.Write([]byte(err.Error()))
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		log.Printf("Ошибка сериализации ответа get-participants: %s", err)
	}
}
