package dto

import models "p004/internal/models"

// ++++++++++++++++++++Для driver++++++++++++++++++++

// Для driver-handlers/get-traffic-violation-handler.go

type GetViolationRequest struct {
	ViolationId int `json:"ViolationId"`
}

type GetViolationIdResponse struct {
	Violation models.GetViolation `json:"Violation"`
}

// Для driver-handlers/get-violations-handler.go (список нарушений водителя)

type GetDriverViolationsRequest struct {
	IdDriver int `json:"IdDriver"`
}

type GetDriverViolationsResponse struct {
	Violations []models.GetDriverViolation `json:"Violations"`
}

// Для driver-handlers/get-traffic-accident-handler.go

type GetAccidentRequest struct {
	AccidentId int `json:"AccidentId"`
}

type GetAccidentResponse struct {
	Accident models.GetAccident `json:"Accident"`
}

// Для driver-handlers/get-driver-accidents.go (список ДТП водителя)

type GetDriverAccidentsRequest struct {
	IdDriver int `json:"IdDriver"`
}

type GetDriverAccidentsResponse struct {
	Accidents []models.GetDriverAccident `json:"Accidents"`
}

// Для driver-handler/get-driver-license-handler.go

type GetLicenseRequest struct {
	LicenseId int `json:"LicenseId"`
}

type GetLicenseResponse struct {
	License models.GetLicense `json:"License"`
}

// Для driver-handlers/get-driver-license.go (список ВУ водителя)

type GetDriverLicensesRequest struct {
	IdDriver int `json:"IdDriver"`
}

type GetDriverLicensesResponse struct {
	Licenses []models.GetDriverLicense `json:"Licenses"`
}

// Для driver-handlers/get-driver-vehicle-handler.go

type GetVehicleRequest struct {
	VehicleId int `json:"VehicleId"`
}

type GetVehicleResponse struct {
	Vehicle models.GetVehicle `json:"Vehicle"`
}

// Для driver-handlers/get-driver-vehicle.go (список ТС водителя)

type GetDriverVehiclesRequest struct {
	IdDriver int `json:"IdDriver"`
}

type GetDriverVehiclesResponse struct {
	Vehicles []models.GetDriverVehicle `json:"Vehicles"`
}

// ++++++++++++++++++++Для inspector++++++++++++++++++++

// Для inspector-handlers/add-violation-handler.go

type AddViolationRequest struct {
	Violation models.ViolationToAdd `json:"TrafficViolation"`
}

// Для inspector-handlers/update-violation-handler.go

type UpdateViolationRequest struct {
	Violation models.ViolationToUpdate `json:"TrafficViolation"`
}

// Для inspector-handlers/delete-violation-handler.go

type DeleteViolationRequest struct {
	IdViolation int `json:"IdViolation"`
}

// Для inspector-handlers/get-violations-handler.go (список всех нарушений)

type GetViolationsResponse struct {
	Violations []models.GetViolationListItem `json:"Violations"`
}

// Для inspector-handlers/add-accident-handler.go

type AddAccidentRequest struct {
	Accident models.AccidentToAdd `json:"TrafficAccident"`
}

// Для inspector-handlers/update-accident-handler.go

type UpdateAccidentRequest struct {
	Accident models.AccidentToUpdate `json:"TrafficAccident"`
}

// Для inspector-handlers/delete-accident-handler.go

type DeleteAccidentRequest struct {
	IdAccident int `json:"IdAccident"`
}

// Для inspector-handlers/get-accidents-handler.go (список всех ДТП)

type GetAccidentsResponse struct {
	Accidents []models.GetAccidentListItem `json:"Accidents"`
}

// Для inspector-handlers/get-participants-handler.go

type GetParticipantsRequest struct {
	IdAccident int `json:"IdAccident"`
}

type GetParticipantsResponse struct {
	Participants []models.GetParticipant `json:"Participants"`
}

// Для inspector-handlers/get-diagram-handler.go

type GetDiagramRequest struct {
	IdAccident int `json:"IdAccident"`
}

type GetDiagramResponse struct {
	Diagram models.GetDiagram `json:"Diagram"`
}

// Для inspector-handlers/add-diagram-handler.gp

type AddDiagramRequest struct {
	Diagram models.DiagramToAdd `json:"AccidentDiagram"`
}

// Для inspector-handlers/update-diagram-handler.go

type UpdateDiagramRequest struct {
	Diagram models.DiagramToUpdate `json:"AccidentDiagram"`
}

// Для inspector-handlers/delete-diagram-handler.go

type DeleteDiagramRequest struct {
	IdDiagram int `json:"IdDiagram"`
}

// Для inspector-handlers/get-diagrams.go (список всех схем ДТП)

type GetDiagramsResponse struct {
	Diagrams []models.GetDiagramListItem `json:"Diagrams"`
}

// Для inspector-handlers/add-involvement.go

type AddInvolvementRequest struct {
	Involvement models.InvolvementToAdd `json:"AccidentInvolvement"`
}

// Для inspector-handlers/update-involvement-handler.go

type UpdateInvolvementRequest struct {
	Involvement models.InvolvementToUpdate `json:"AccidentInvolvement"`
}

// Для inspector-handlers/delete-involvement-handler.go

type DeleteInvolvementRequest struct {
	IdInvolvement int `json:"IdInvolvement"`
}

// Для inspector-handlers/get-involvements.go (список всех участий)

type GetInvolvementsResponse struct {
	Involvements []models.GetInvolvementListItem `json:"Involvements"`
}

// ++++++++++++++++++++Для registry++++++++++++++++++++

// Для registry-handlers/add-driver-handler.go

type AddDriverRequest struct {
	Driver models.DriverToAdd `json:"DriverToAdd"`
}

// Для registry-handlers/update-driver-handler.go

type UpdateDriverRequest struct {
	Driver models.DriverToUpdate `json:"DriverToUpdate"`
}

// Для registry-handlers/delete-driver-handler.go

type DeleteDriverRequest struct {
	IdDriver int `json:"IdDriver"`
}

// Для registry-handlers/get-drivers-handler.go

type GetDriversResponse struct {
	Drivers []models.GetDriverListItem `json:"Drivers"`
}

// Для registry-handlers/add-vehicle-handler.go

type AddVehicleRequest struct {
	Vehicle models.VehicleToAdd `json:"VehicleToAdd"`
}

// Для registry-handlers/update-vehicle-handler.go

type UpdateVehicleRequest struct {
	Vehicle models.VehicleToUpdate `json:"VehicleToUpdate"`
}

// Для registry-handlers/delete-vehicle-handler.go

type DeleteVehicleRequest struct {
	IdVehicle int `json:"IdVehicle"`
}

// Для registry-handlers/get-vehicles-handler.go

type GetVehiclesResponse struct {
	Vehicles []models.GetVehicleListItem `json:"Vehicles"`
}

// Для registry-handlers/add-license-handler.go

type AddLicenseRequest struct {
	License models.LicenseToAdd `json:"DriverLicenseToAdd"`
}

// Для registry-handlers/update-license-handler.go

type UpdateLicenseRequest struct {
	License models.LicenseToUpdate `json:"DriverLicenseToUpdate"`
}

// Для registry-handlers/delete-license-handler.go

type DeleteLicenseRequest struct {
	IdDriverLicense int `json:"IdDriverLicense"`
}

// Для registry-handlers/get-licenses-handler.go

type GetLicensesResponse struct {
	Licenses []models.GetLicenseListItem `json:"Licenses"`
}

// Для registry-handlers/add-driving-handler.go

type AddDrivingRequest struct {
	Driving models.DrivingToAdd `json:"DrivingToAdd"`
}

// Для registry-handlers/get-drivings-handler.go (если добавишь ручку /api/drivings/get)

type GetDrivingsResponse struct {
	Drivings []models.GetDrivingListItem `json:"Drivings"`
}
