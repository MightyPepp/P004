package inspector_handlers

import (
	"encoding/json"
	"log"
	"net/http"

	dto "p004/internal/transport/http/dto"
)

func (h *InspectorHandler) GetViolations(w http.ResponseWriter, r *http.Request) {
	var resp dto.GetViolationsResponse
	defer r.Body.Close()

	// Тело запроса не обязательно: ручка отдаёт все нарушения.
	// Если тело пустое — json.Decoder вернёт io.EOF, это ок.
	var req struct{}
	_ = json.NewDecoder(r.Body).Decode(&req)

	var err error

	resp.Violations, err = h.insServ.GetViolations()
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Ошибка запроса к базе по get-violations:\n"))
		w.Write([]byte(err.Error()))
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		log.Printf("Ошибка сериализации ответа get-violations: %s", err)
	}
}
