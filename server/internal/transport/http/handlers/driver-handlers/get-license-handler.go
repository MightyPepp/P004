package driver_handlers

import (
	"encoding/json"
	"net/http"

	dto "p004/internal/transport/http/dto"
)

func (h *DriverHandler) GetLicense(w http.ResponseWriter, r *http.Request) {
	var req dto.GetDriverLicenseByDriverLicenseIdRequest
	var resp dto.GetDriverLicenseByDriverLicenseIdResponse
	defer r.Body.Close()

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Ошибка при парсинге id ВУ"))
		return
	}

	resp.DriverLicense, err = h.drvServ.GetLicense(req.IdDriverLicense)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Ошибка запроса к базе по get-driver-license:\n"))
		w.Write([]byte(err.Error()))
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte("Ответ\n"))
	w.Write([]byte(resp.DriverLicense.Category))
	w.Write([]byte("\n"))
}
