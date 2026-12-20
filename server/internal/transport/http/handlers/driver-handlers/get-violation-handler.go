package driver_handlers

import (
	"encoding/json"
	"net/http"

	dto "p004/internal/transport/http/dto"
)

func (h *DriverHandler) GetViolation(w http.ResponseWriter, r *http.Request) {
	var req dto.GetViolationRequest
	var resp dto.GetViolationIdResponse
	defer r.Body.Close()

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Ошибка при парсинге id водителя"))
		return
	}

	resp.Violation, err = h.drvServ.GetViolation(req.ViolationId)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Ошибка запроса к базе по get-traffic-violation:\n"))
		w.Write([]byte(err.Error()))
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte("Ответ\n"))
	w.Write([]byte(resp.Violation.ViolationLocation))
	w.Write([]byte("\n"))
	w.Write([]byte(resp.Violation.ViolationType))
	w.Write([]byte("\n"))
	w.Write([]byte(resp.Violation.DriverFIO))
	w.Write([]byte("\n"))
	w.Write([]byte(resp.Violation.VehicleLicensePlate))
	w.Write([]byte("\n"))
}
