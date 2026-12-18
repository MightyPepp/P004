package dto

import (
	models "p004/internal/models"
)

// Для domain-entity-driver

type DriverIdRequest struct {
	TrafficViolationId models.TrafficViolationId `json:"TrafficViolationId"`
	DriverId           models.DriverId           `json:"DriverId"`
}

type DriverResponse struct {
	TrafficViolation models.TrafficViolation `json:"TrafficViolation"`
}

// Для domain-entity-registry

type RegisterDriverRequest struct {
	DriverToAdd models.DriverToAdd `json:"DriverToAdd"`
}
