package dto

import (
	models "p004/internal/models"
)

// ++++++++++++++++++++Для domain-entity-driver++++++++++++++++++++
// TODO: убрать излишние кастомные int типы

// Для GetTrafficViolation

type GetTrafficViolationByTrafficViolationIdIdRequest struct {
	TrafficViolationId models.TrafficViolationId `json:"TrafficViolationId"`
	DriverId           models.DriverId           `json:"DriverId"`
}

type GetTrafficViolationByTrafficViolationIdIdResponse struct {
	TrafficViolation models.GetTrafficViolation `json:"TrafficViolation"`
}

// Для GetTrafficAccident

type GetTrafficAccidentByTrafficAccidentIdRequest struct {
	IdAccident int `json:"IdAccident"`
}

type GetTrafficAccidentByTrafficAccidentIdResponse struct {
	TrafficAccident models.GetTrafficAccident `json:"TrafficAccident"`
}

// Для GetDriverLicense

type GetDriverLicenseByDriverLicenseIdRequest struct {
	IdDriverLicense int `json:"IdDriverLicense"`
}

type GetDriverLicenseByDriverLicenseIdResponse struct {
	DriverLicense models.GetDriverLicense `json:"DriverLicense"`
}

// Для GetVehicle

type GetVehicleByVehicleIdRequest struct {
	VehicleId int `json:"VehicleId"`
}

type GetVehicleByVehicleIdResponse struct {
	Vehicle models.GetVehicle `json:"Vehicle"`
}

// ++++++++++++++++++++Для domain-entity-inspector++++++++++++++++++++

// Для RegisterTrafficViolation

type RegisterTrafficViolationRequest struct {
	TrafficViolation models.RegisterTrafficViolation `json:"TrafficViolation"`
}

// Для RegisterTrafficAccident

type RegisterTrafficAccidentRequest struct {
	TrafficAccident models.TrafficAccidentToAdd `json:"TrafficAccident"`
}

// Для RegisterAccidentDiagram

type RegisterAccidentDiagramRequest struct {
	AccidentDiagram models.AccidentDiagramToAdd `json:"AccidentDiagram"`
}

// Для RegisterAccidentInvolvement

type RegisterAccidentInvolvement struct {
	AccidentInvolvement models.AccidentInvolvementToAdd `json:"AccidentInvolvement"`
}

// ++++++++++++++++++++Для domain-entity-registry++++++++++++++++++++

// Для RegisterDriver

type RegisterDriverRequest struct {
	DriverToAdd models.DriverToAdd `json:"DriverToAdd"`
}

// Для RegisterVehicle

type RegisterVehicleRequest struct {
	VehicleToAdd models.VehicleToAdd `json:"VehicleToAdd"`
}

// Для RegisterDriverLicense

type RegisterDriverLicenseRequest struct {
	DriverLicenseToAdd models.DriverLicenseToAdd `json:"DriverLicenseToAdd"`
}

// Для RegisterDriving

type RegisterDrivingRequest struct {
	DrivingToAdd models.DrivingToAdd `json:"DrivingToAdd"`
}
