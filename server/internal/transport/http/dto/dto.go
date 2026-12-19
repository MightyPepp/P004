package dto

import (
	models "p004/internal/models"
)

// Для domain-entity-driver

type GetTrafficViolationByDriverIdRequest struct {
	TrafficViolationId models.TrafficViolationId `json:"TrafficViolationId"`
	DriverId           models.DriverId           `json:"DriverId"`
}

type GetTrafficViolationByDriverResponse struct {
	TrafficViolation models.GetTrafficViolation `json:"TrafficViolation"`
}

// Для domain-entity-inspector

type RegisterTrafficViolationRequest struct {
	TrafficViolation models.RegisterTrafficViolation `json:"TrafficViolation"`
}

// Для domain-entity-registry

type RegisterDriverRequest struct {
	DriverToAdd models.DriverToAdd `json:"DriverToAdd"`
}

type RegisterVehicleRequest struct {
	VehicleToAdd models.VehicleToAdd `json:"VehicleToAdd"`
}

type RegisterDriverLicenseRequest struct {
	DriverLicenseToAdd models.DriverLicenseToAdd `json:"DriverLicenseToAdd"`
}

type RegisterDrivingRequest struct {
	DrivingToAdd models.DrivingToAdd `json:"DrivingToAdd"`
}
