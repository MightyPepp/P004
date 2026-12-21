package inspector_handlers

import (
	"encoding/json"
	"log"
	"net/http"

	dto "p004/internal/transport/http/dto"
)

func (h *InspectorHandler) GetInvolvements(w http.ResponseWriter, r *http.Request) {
	var resp dto.GetInvolvementsResponse
	defer r.Body.Close()

	var req struct{}
	_ = json.NewDecoder(r.Body).Decode(&req)

	var err error
	resp.Involvements, err = h.insServ.GetInvolvements()
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Ошибка запроса к базе по get-involvements:\n"))
		w.Write([]byte(err.Error()))
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		log.Printf("Ошибка сериализации ответа get-involvements: %s", err)
	}
}
