package driver_handlers

import (
	"encoding/json"
	"net/http"

	dto "p004/internal/transport/http/dto"
)

func (h *DriverHandler) GetVehicle(w http.ResponseWriter, r *http.Request) {
	var req dto.GetVehicleByVehicleIdRequest
	var resp dto.GetVehicleByVehicleIdResponse
	defer r.Body.Close()

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Ошибка при парсинге id ТС"))
		return
	}

	resp.Vehicle, err = h.drvServ.GetVehicle(req.VehicleId)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Ошибка запроса к базе по get-vehicle:\n"))
		w.Write([]byte(err.Error()))
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte("Ответ\n"))
	w.Write([]byte(resp.Vehicle.LicensePlate))
	w.Write([]byte("\n"))
	w.Write([]byte(resp.Vehicle.VIN))
	w.Write([]byte("\n"))
	w.Write([]byte(resp.Vehicle.Mark))
	w.Write([]byte("\n"))
	w.Write([]byte(resp.Vehicle.Model))
	w.Write([]byte("\n"))
	w.Write([]byte(resp.Vehicle.Color))
	w.Write([]byte("\n"))
}
