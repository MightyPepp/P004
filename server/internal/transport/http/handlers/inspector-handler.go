package handlers

import (
	"encoding/json"
	"log"
	"net/http"

	dto "p004/internal/transport/http/dto"

	srv "p004/internal/service"
)

type InspectorHandler struct {
	insServ *srv.InspectorService
}

func NewInspectorHandler(_insServ *srv.InspectorService) *InspectorHandler {
	return &InspectorHandler{
		insServ: _insServ,
	}
}

// Для RegisterTrafficViolation

func (h *InspectorHandler) RegisterTrafficViolation(w http.ResponseWriter, r *http.Request) {
	var req dto.RegisterTrafficViolationRequest
	defer r.Body.Close()

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Ошибка при парсинге dto нарушения"))
		return
	}

	log.Printf("Распарсили %+v", req.TrafficViolation)

	err = h.insServ.RegisterTrafficViolation(req.TrafficViolation)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Ошибка запроса к базе по register-driver:\n"))
		w.Write([]byte(err.Error()))
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Ответ\n"))
}

// Для RegisterTrafficViolation

func (h *InspectorHandler) RegisterTrafficAccident(w http.ResponseWriter, r *http.Request) {
	var req dto.RegisterTrafficAccidentRequest
	defer r.Body.Close()

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Ошибка при парсинге dto ДТП"))
		return
	}

	log.Printf("Распарсили %+v", req.TrafficAccident)

	err = h.insServ.RegisterTrafficAccident(req.TrafficAccident)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Ошибка запроса к базе по register-traffic-accident:\n"))
		w.Write([]byte(err.Error()))
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Ответ\n"))
}

// Для RegisterAccidentDiagram

func (h *InspectorHandler) RegisterAccidentDiagram(w http.ResponseWriter, r *http.Request) {
	var req dto.RegisterAccidentDiagramRequest
	defer r.Body.Close()

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Ошибка при парсинге dto схемы ДТПП"))
		return
	}

	log.Printf("Распарсили %+v", req.AccidentDiagram)

	err = h.insServ.RegisterAccidentDiagram(req.AccidentDiagram)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Ошибка запроса к базе по register-accident-diagram:\n"))
		w.Write([]byte(err.Error()))
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Ответ\n"))
}

// Для RegisterAccidentInvolvement

func (h *InspectorHandler) RegisterAccidentInvolvement(w http.ResponseWriter, r *http.Request) {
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

	err = h.insServ.RegisterAccidentInvolvement(req.AccidentInvolvement)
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
