package dto

import (
	models "p004/internal/models"
)

type DriverIdRequest struct {
	TrafficViolationId models.TrafficViolationId `json:"TrafficViolationId"`
	DriverId           models.DriverId           `json:"DriverId"`
}

type DriverResponse struct {
	TrafficViolation models.TrafficViolation `json:"TrafficViolation"`
}
