package models

//
// import (
// 	"time"
// )
//
// // ++++++++++++++++++++Для driver++++++++++++++++++++
//
// // Для driver-handlers/get-traffic-violation-handler.go
//
// type GetViolation struct {
// 	ViolationDate       time.Time `json:"ViolationDate" db:"violation_date"`
// 	ViolationLocation   string    `json:"ViolationLocation" db:"violation_location"`
// 	ViolationType       string    `json:"ViolationType" db:"violation_type"`
// 	DriverFIO           string    `json:"DriverFIO" db:"fio"`
// 	VehicleLicensePlate string    `json:"VehicleLicensePlate" db:"license_plate"`
// }
//
// // Для driver-handlers/get-traffic-accident-handler.go
//
// type GetAccident struct {
// 	AccidentDate        time.Time `json:"AccidentDate" db:"accident_date"`
// 	AccidentTime        string    `json:"AccidentTime" db:"accident_time"` // Postgre распарсит через CAST в TIME :)
// 	AccidentLocation    string    `json:"AccidentLocation" db:"accident_location"`
// 	AccidentDescription string    `json:"AccidentDescription" db:"accident_description"`
// }
//
// // Для driver-handler/get-driver-license-handler.go
//
// type GetLicense struct {
// 	IdDriver       int       `json:"IdDriver" db:"id_driver"`
// 	IssueDate      time.Time `json:"IssueDate" db:"issue_date"`
// 	ExpirationDate time.Time `json:"ExpirationDate" db:"expiration_date"`
// 	Category       string    `json:"Category" db:"category"`
// }
//
// // Для driver-handlers/get-driver-vehicle-handler.go
//
// type GetVehicle struct {
// 	LicensePlate      string `json:"LicensePlate" db:"license_plate"`
// 	VIN               string `json:"VIN" db:"vin"`
// 	Mark              string `json:"Mark" db:"mark"`
// 	Model             string `json:"Model" db:"model"`
// 	YearOfManufacture int    `json:"YearOfManufacture" db:"year_of_manufacture"`
// 	Color             string `json:"Color" db:"color"`
// }
//
// // ++++++++++++++++++++Для inspector++++++++++++++++++++
//
// // Для inspector-handlers/add-violation-handler.go
//
// type ViolationToAdd struct {
// 	IdDriver          int       `json:"IdDriver" db:"id_driver"`
// 	IdVehicle         int       `json:"IdVehicle" db:"id_vehicle"`
// 	ViolationDate     time.Time `json:"ViolationDate" db:"violation_date"`
// 	ViolationTime     string    `json:"ViolationTime" db:"violation_time"` // Postgre распарсит через CAST в TIME :)
// 	ViolationLocation string    `json:"ViolationLocation" db:"violation_location"`
// 	ViolationType     string    `json:"ViolationType" db:"violation_type"`
// 	FineAmount        int       `json:"FineAmount" db:"fine_amount"`
// }
//
// // Для inspector-handlers/add-accident-handler.go
//
// type AccidentToAdd struct {
// 	AccidentDate        time.Time `json:"AccidentDate" db:"accident_time"`
// 	AccidentTime        string    `json:"AccidentTime" db:"accident_time"` // Postgre распарсит через CAST в TIME :)
// 	AccidentLocation    string    `json:"AccidentLocation" db:"accident_location"`
// 	AccidentDescription string    `json:"AccidentDescription" db:"accident_description"`
// }
//
// // Для inspector-handlers/add-diagram-handler.gp
//
// type DiagramToAdd struct {
// 	IdAccident          int    `json:"IdAccident" db:"id_accident"`
// 	AccidentDescription string `json:"AccidentDescription" db:"accident_description"`
// }
//
// // Для inspector-handlers/add-involvement.go
//
// type InvolvementToAdd struct {
// 	IdAccident   int    `json:"IdAccident" db:"id_accident"`
// 	IdDriver     int    `json:"IdDriver" db:"id_driver"`
// 	IdVehicle    int    `json:"IdVehicle" db:"id_vehicle"`
// 	DamageDegree string `json:"DamageDegree" db:"damage_degree"`
// 	Culpability  bool   `json:"Culpability" db:"culpability"`
// }
//
// // ++++++++++++++++++++Для registry++++++++++++++++++++
//
// // Для registry-handlers/add-driver-handler.go
//
// type DriverToAdd struct {
// 	FIO         string    `json:"FIO" db:"fio"`
// 	Birthday    time.Time `json:"Birthday" db:"birthday"`
// 	Address     string    `json:"Address" db:"address"`
// 	PhoneNumber string    `json:"PhoneNumber" db:"phone_number"`
// }
//
// // Для registry-handlers/add-vehicle-handler.go
//
// type VehicleToAdd struct {
// 	LicensePlate      string `json:"LicensePlate" db:"license_plate"`
// 	VIN               string `json:"VIN" db:"vin"`
// 	Mark              string `json:"Mark" db:"mark"`
// 	Model             string `json:"Model" db:"model"`
// 	YearOfManufacture int    `json:"YearOfManufacture" db:"year_of_manufacture"`
// 	Color             string `json:"Color" db:"color"`
// }
//
// // Для registry-handlers/add-license-handler.go
//
// type LicenseToAdd struct {
// 	IdDriver       int       `json:"IdDriver" db:"id_driver"`
// 	IssueDate      time.Time `json:"IssueDate" db:"issue_date"`
// 	ExpirationDate time.Time `json:"ExpirationDate" db:"expiration_date"`
// 	Category       string    `json:"Category" db:"category"`
// }
//
// // Для registry-handlers/add-driving-handler.go
//
// type DrivingToAdd struct {
// 	IdVehicle int `json:"IdVehicle" db:"id_vehicle"`
// 	IdDriver  int `json:"IdDriver" db:"id_driver"`
// }
