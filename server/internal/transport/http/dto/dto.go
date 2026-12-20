package dto

// import models "p004/internal/models"
//
// // ++++++++++++++++++++Для driver++++++++++++++++++++
//
// // Для driver-handlers/get-traffic-violation-handler.go
//
// type GetViolationRequest struct {
// 	ViolationId int `json:"ViolationId"`
// }
//
// type GetViolationIdResponse struct {
// 	Violation models.GetViolation `json:"Violation"`
// }
//
// // Для driver-handlers/get-traffic-accident-handler.go
//
// type GetAccidentRequest struct {
// 	AccidentId int `json:"AccidentId"`
// }
//
// type GetAccidentResponse struct {
// 	Accident models.GetAccident `json:"Accident"`
// }
//
// // Для driver-handler/get-driver-license-handler.go
//
// type GetLicenseRequest struct {
// 	LicenseId int `json:"LicenseId"`
// }
//
// type GetLicenseResponse struct {
// 	License models.GetLicense `json:"License"`
// }
//
// // Для driver-handlers/get-driver-vehicle-handler.go
//
// type GetVehicleRequest struct {
// 	VehicleId int `json:"VehicleId"`
// }
//
// type GetVehicleResponse struct {
// 	Vehicle models.GetVehicle `json:"Vehicle"`
// }
//
// // ++++++++++++++++++++Для inspector++++++++++++++++++++
//
// // Для inspector-handlers/add-violation-handler.go
//
// type AddViolationRequest struct {
// 	Violation models.ViolationToAdd `json:"TrafficViolation"`
// }
//
// // Для inspector-handlers/add-accident-handler.go
//
// type AddAccidentRequest struct {
// 	Accident models.AccidentToAdd `json:"TrafficAccident"`
// }
//
// // Для inspector-handlers/add-diagram-handler.gp
//
// type AddDiagramRequest struct {
// 	Diagram models.DiagramToAdd `json:"AccidentDiagram"`
// }
//
// // Для inspector-handlers/add-involvement.go
//
// type AddInvolvementRequest struct {
// 	Involvement models.InvolvementToAdd `json:"AccidentInvolvement"`
// }
//
// // ++++++++++++++++++++Для registry++++++++++++++++++++
//
// // Для registry-handlers/add-driver-handler.go
//
// type AddDriverRequest struct {
// 	Driver models.DriverToAdd `json:"DriverToAdd"`
// }
//
// // Для registry-handlers/add-vehicle-handler.go
//
// type AddVehicleRequest struct {
// 	Vehicle models.VehicleToAdd `json:"VehicleToAdd"`
// }
//
// // Для registry-handlers/add-license-handler.go
//
// type AddLicenseRequest struct {
// 	License models.LicenseToAdd `json:"DriverLicenseToAdd"`
// }
//
// // Для registry-handlers/add-driving-handler.go
//
// type AddDrivingRequest struct {
// 	Driving models.DrivingToAdd `json:"DrivingToAdd"`
// }
