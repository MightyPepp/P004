package inspector_handlers

import (
	"encoding/json"
	"log"
	"net/http"
	dto "p004/internal/transport/http/dto"
)

func (h *InspectorHandler) AddInvolvement(w http.ResponseWriter, r *http.Request) {
	var req dto.RegisterAccidentInvolvement
	defer r.Body.Close()

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Ошибка при парсинге dto участия в ДТП"))
		return
	}

	log.Printf("Распарсили %+v", req.AccidentInvolvement)

	err = h.insServ.AddInvolvement(req.AccidentInvolvement)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Ошибка запроса к базе по register-accident-involvement:\n"))
		w.Write([]byte(err.Error()))
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Ответ\n"))
}
