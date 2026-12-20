package driver_handlers

import (
	"encoding/json"
	"net/http"

	dto "p004/internal/transport/http/dto"
)

func (h *DriverHandler) GetAccident(w http.ResponseWriter, r *http.Request) {
	var req dto.GetTrafficAccidentByTrafficAccidentIdRequest
	var resp dto.GetTrafficAccidentByTrafficAccidentIdResponse
	defer r.Body.Close()

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Ошибка при парсинге id ДТП"))
		return
	}

	resp.TrafficAccident, err = h.drvServ.GetAccident(req.IdAccident)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Ошибка запроса к базе по get-traffic-accident:\n"))
		w.Write([]byte(err.Error()))
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte("Ответ\n"))
	w.Write([]byte("\n"))
	w.Write([]byte(resp.TrafficAccident.AccidentLocation))
	w.Write([]byte("\n"))
	w.Write([]byte(resp.TrafficAccident.AccidentDescription))
	w.Write([]byte("\n"))
}
