package models

import (
	"time"
)

// ++++++++++++++++++++Для driver++++++++++++++++++++

// Для driver-handlers/get-traffic-violation-handler.go

type GetViolation struct {
	ViolationDate       time.Time `json:"ViolationDate" db:"violation_date"`
	ViolationLocation   string    `json:"ViolationLocation" db:"violation_location"`
	ViolationType       string    `json:"ViolationType" db:"violation_type"`
	DriverFIO           string    `json:"DriverFIO" db:"fio"`
	VehicleLicensePlate string    `json:"VehicleLicensePlate" db:"license_plate"`
}

// Для driver-handlers/get-violations-handler.go (список нарушений водителя)

type GetDriverViolation struct {
	IdViolation         int       `json:"IdViolation" db:"id_violation"`
	ViolationDate       time.Time `json:"ViolationDate" db:"violation_date"`
	ViolationTime       string    `json:"ViolationTime" db:"violation_time"` // Postgre распарсит через CAST в TIME :)
	ViolationLocation   string    `json:"ViolationLocation" db:"violation_location"`
	ViolationType       string    `json:"ViolationType" db:"violation_type"`
	FineAmount          float64   `json:"FineAmount" db:"fine_amount"`
	VehicleLicensePlate string    `json:"VehicleLicensePlate" db:"license_plate"`
}

// Для driver-handlers/get-traffic-accident-handler.go

type GetAccident struct {
	AccidentDate        time.Time `json:"AccidentDate" db:"accident_date"`
	AccidentTime        string    `json:"AccidentTime" db:"accident_time"` // Postgre распарсит через CAST в TIME :)
	AccidentLocation    string    `json:"AccidentLocation" db:"accident_location"`
	AccidentDescription string    `json:"AccidentDescription" db:"accident_description"`
}

// Для driver-handlers/get-driver-accidents.go (список ДТП водителя)

type GetDriverAccident struct {
	IdAccident          int       `json:"IdAccident" db:"id_accident"`
	AccidentDate        time.Time `json:"AccidentDate" db:"accident_date"`
	AccidentTime        string    `json:"AccidentTime" db:"accident_time"` // Postgre распарсит через CAST в TIME :)
	AccidentLocation    string    `json:"AccidentLocation" db:"accident_location"`
	AccidentDescription string    `json:"AccidentDescription" db:"accident_description"`
	DamageDegree        string    `json:"DamageDegree" db:"damage_degree"`
	Culpability         bool      `json:"Culpability" db:"culpability"`
}

// Для driver-handler/get-driver-license-handler.go

type GetLicense struct {
	IdDriver       int       `json:"IdDriver" db:"id_driver"`
	IssueDate      time.Time `json:"IssueDate" db:"issue_date"`
	ExpirationDate time.Time `json:"ExpirationDate" db:"expiration_date"`
	Category       string    `json:"Category" db:"category"`
}

// Для driver-handlers/get-driver-license.go (список ВУ водителя)

type GetDriverLicense struct {
	IdDriverLicense int       `json:"IdDriverLicense" db:"id_driver_license"`
	IdDriver        int       `json:"IdDriver" db:"id_driver"`
	IssueDate       time.Time `json:"IssueDate" db:"issue_date"`
	ExpirationDate  time.Time `json:"ExpirationDate" db:"expiration_date"`
	Category        string    `json:"Category" db:"category"`
}

// Для driver-handlers/get-driver-vehicle-handler.go

type GetVehicle struct {
	LicensePlate      string `json:"LicensePlate" db:"license_plate"`
	VIN               string `json:"VIN" db:"vin"`
	Mark              string `json:"Mark" db:"mark"`
	Model             string `json:"Model" db:"model"`
	YearOfManufacture int    `json:"YearOfManufacture" db:"year_of_manufacture"`
	Color             string `json:"Color" db:"color"`
}

// Для driver-handlers/get-driver-vehicle.go (список ТС водителя)

type GetDriverVehicle struct {
	IdVehicle         int    `json:"IdVehicle" db:"id_vehicle"`
	LicensePlate      string `json:"LicensePlate" db:"license_plate"`
	VIN               string `json:"VIN" db:"vin"`
	Mark              string `json:"Mark" db:"mark"`
	Model             string `json:"Model" db:"model"`
	YearOfManufacture int    `json:"YearOfManufacture" db:"year_of_manufacture"`
	Color             string `json:"Color" db:"color"`
}

// ++++++++++++++++++++Для inspector++++++++++++++++++++

// Для inspector-handlers/add-violation-handler.go

type ViolationToAdd struct {
	IdDriver          int       `json:"IdDriver" db:"id_driver"`
	IdVehicle         int       `json:"IdVehicle" db:"id_vehicle"`
	ViolationDate     time.Time `json:"ViolationDate" db:"violation_date"`
	ViolationTime     string    `json:"ViolationTime" db:"violation_time"` // Postgre распарсит через CAST в TIME :)
	ViolationLocation string    `json:"ViolationLocation" db:"violation_location"`
	ViolationType     string    `json:"ViolationType" db:"violation_type"`
	FineAmount        int       `json:"FineAmount" db:"fine_amount"`
}

// Для inspector-handlers/update-violation-handler.go

type ViolationToUpdate struct {
	IdViolation       int       `json:"IdViolation" db:"id_violation"`
	IdDriver          int       `json:"IdDriver" db:"id_driver"`
	IdVehicle         int       `json:"IdVehicle" db:"id_vehicle"`
	ViolationDate     time.Time `json:"ViolationDate" db:"violation_date"`
	ViolationTime     string    `json:"ViolationTime" db:"violation_time"` // Postgre распарсит через CAST в TIME :)
	ViolationLocation string    `json:"ViolationLocation" db:"violation_location"`
	ViolationType     string    `json:"ViolationType" db:"violation_type"`
	FineAmount        int       `json:"FineAmount" db:"fine_amount"`
}

// Для inspector-handlers/get-violations-handler.go (список всех нарушений)

type GetViolationListItem struct {
	IdViolation         int       `json:"IdViolation" db:"id_violation"`
	IdDriver            int       `json:"IdDriver" db:"id_driver"`
	IdVehicle           int       `json:"IdVehicle" db:"id_vehicle"`
	ViolationDate       time.Time `json:"ViolationDate" db:"violation_date"`
	ViolationTime       string    `json:"ViolationTime" db:"violation_time"` // Postgre распарсит через CAST в TIME :)
	ViolationLocation   string    `json:"ViolationLocation" db:"violation_location"`
	ViolationType       string    `json:"ViolationType" db:"violation_type"`
	FineAmount          float64   `json:"FineAmount" db:"fine_amount"`
	DriverFIO           string    `json:"DriverFIO" db:"fio"`
	VehicleLicensePlate string    `json:"VehicleLicensePlate" db:"license_plate"`
}

// Для inspector-handlers/add-accident-handler.go

type AccidentToAdd struct {
	AccidentDate        time.Time `json:"AccidentDate" db:"accident_time"`
	AccidentTime        string    `json:"AccidentTime" db:"accident_time"` // Postgre распарсит через CAST в TIME :)
	AccidentLocation    string    `json:"AccidentLocation" db:"accident_location"`
	AccidentDescription string    `json:"AccidentDescription" db:"accident_description"`
}

// Для inspector-handlers/update-accident-handler.go

type AccidentToUpdate struct {
	IdAccident          int       `json:"IdAccident" db:"id_accident"`
	AccidentDate        time.Time `json:"AccidentDate" db:"accident_time"`
	AccidentTime        string    `json:"AccidentTime" db:"accident_time"` // Postgre распарсит через CAST в TIME :)
	AccidentLocation    string    `json:"AccidentLocation" db:"accident_location"`
	AccidentDescription string    `json:"AccidentDescription" db:"accident_description"`
}

// Для inspector-handlers/get-accidents-handler.go (список всех ДТП)

type GetAccidentListItem struct {
	IdAccident          int       `json:"IdAccident" db:"id_accident"`
	AccidentDate        time.Time `json:"AccidentDate" db:"accident_date"`
	AccidentTime        string    `json:"AccidentTime" db:"accident_time"` // Postgre распарсит через CAST в TIME :)
	AccidentLocation    string    `json:"AccidentLocation" db:"accident_location"`
	AccidentDescription string    `json:"AccidentDescription" db:"accident_description"`
}

// Для inspector-handlers/get-participants-handler.go (участники ДТП)

type GetParticipant struct {
	IdInvolvement       int    `json:"IdInvolvement" db:"id_involvement"`
	IdAccident          int    `json:"IdAccident" db:"id_accident"`
	IdDriver            int    `json:"IdDriver" db:"id_driver"`
	IdVehicle           int    `json:"IdVehicle" db:"id_vehicle"`
	DamageDegree        string `json:"DamageDegree" db:"damage_degree"`
	Culpability         bool   `json:"Culpability" db:"culpability"`
	DriverFIO           string `json:"DriverFIO" db:"fio"`
	VehicleLicensePlate string `json:"VehicleLicensePlate" db:"license_plate"`
}

// Для inspector-handlers/get-diagram-handler.go (схема ДТП)

type GetDiagram struct {
	IdDiagram           int    `json:"IdDiagram" db:"id_diagram"`
	IdAccident          int    `json:"IdAccident" db:"id_accident"`
	AccidentDescription string `json:"AccidentDescription" db:"accident_description"`
}

// Для inspector-handlers/add-diagram-handler.gp

type DiagramToAdd struct {
	IdAccident          int    `json:"IdAccident" db:"id_accident"`
	AccidentDescription string `json:"AccidentDescription" db:"accident_description"`
}

// Для inspector-handlers/update-diagram-handler.go

type DiagramToUpdate struct {
	IdDiagram           int    `json:"IdDiagram" db:"id_diagram"`
	IdAccident          int    `json:"IdAccident" db:"id_accident"`
	AccidentDescription string `json:"AccidentDescription" db:"accident_description"`
}

// Для inspector-handlers/get-diagrams.go (список всех схем ДТП)

type GetDiagramListItem struct {
	IdDiagram           int    `json:"IdDiagram" db:"id_diagram"`
	IdAccident          int    `json:"IdAccident" db:"id_accident"`
	AccidentDescription string `json:"AccidentDescription" db:"accident_description"`
}

// Для inspector-handlers/add-involvement.go

type InvolvementToAdd struct {
	IdAccident   int    `json:"IdAccident" db:"id_accident"`
	IdDriver     int    `json:"IdDriver" db:"id_driver"`
	IdVehicle    int    `json:"IdVehicle" db:"id_vehicle"`
	DamageDegree string `json:"DamageDegree" db:"damage_degree"`
	Culpability  bool   `json:"Culpability" db:"culpability"`
}

// Для inspector-handlers/update-involvement-handler.go

type InvolvementToUpdate struct {
	IdInvolvement int    `json:"IdInvolvement" db:"id_involvement"`
	IdAccident    int    `json:"IdAccident" db:"id_accident"`
	IdDriver      int    `json:"IdDriver" db:"id_driver"`
	IdVehicle     int    `json:"IdVehicle" db:"id_vehicle"`
	DamageDegree  string `json:"DamageDegree" db:"damage_degree"`
	Culpability   bool   `json:"Culpability" db:"culpability"`
}

// Для inspector-handlers/get-involvements.go (список всех участий)

type GetInvolvementListItem struct {
	IdInvolvement       int    `json:"IdInvolvement" db:"id_involvement"`
	IdAccident          int    `json:"IdAccident" db:"id_accident"`
	IdDriver            int    `json:"IdDriver" db:"id_driver"`
	IdVehicle           int    `json:"IdVehicle" db:"id_vehicle"`
	DamageDegree        string `json:"DamageDegree" db:"damage_degree"`
	Culpability         bool   `json:"Culpability" db:"culpability"`
	DriverFIO           string `json:"DriverFIO" db:"fio"`
	VehicleLicensePlate string `json:"VehicleLicensePlate" db:"license_plate"`
}

// ++++++++++++++++++++Для registry++++++++++++++++++++

// Для registry-handlers/add-driver-handler.go

type DriverToAdd struct {
	FIO         string    `json:"FIO" db:"fio"`
	Birthday    time.Time `json:"Birthday" db:"birthday"`
	Address     string    `json:"Address" db:"address"`
	PhoneNumber string    `json:"PhoneNumber" db:"phone_number"`
}

// Для registry-handlers/update-driver-handler.go

type DriverToUpdate struct {
	IdDriver    int       `json:"IdDriver" db:"id_driver"`
	FIO         string    `json:"FIO" db:"fio"`
	Birthday    time.Time `json:"Birthday" db:"birthday"`
	Address     string    `json:"Address" db:"address"`
	PhoneNumber string    `json:"PhoneNumber" db:"phone_number"`
}

// Для registry-handlers/get-drivers-handler.go (список всех водителей)

type GetDriverListItem struct {
	IdDriver    int       `json:"IdDriver" db:"id_driver"`
	FIO         string    `json:"FIO" db:"fio"`
	Birthday    time.Time `json:"Birthday" db:"birthday"`
	Address     string    `json:"Address" db:"address"`
	PhoneNumber string    `json:"PhoneNumber" db:"phone_number"`
}

// Для registry-handlers/add-vehicle-handler.go

type VehicleToAdd struct {
	LicensePlate      string `json:"LicensePlate" db:"license_plate"`
	VIN               string `json:"VIN" db:"vin"`
	Mark              string `json:"Mark" db:"mark"`
	Model             string `json:"Model" db:"model"`
	YearOfManufacture int    `json:"YearOfManufacture" db:"year_of_manufacture"`
	Color             string `json:"Color" db:"color"`
}

// Для registry-handlers/update-vehicle-handler.go

type VehicleToUpdate struct {
	IdVehicle         int    `json:"IdVehicle" db:"id_vehicle"`
	LicensePlate      string `json:"LicensePlate" db:"license_plate"`
	VIN               string `json:"VIN" db:"vin"`
	Mark              string `json:"Mark" db:"mark"`
	Model             string `json:"Model" db:"model"`
	YearOfManufacture int    `json:"YearOfManufacture" db:"year_of_manufacture"`
	Color             string `json:"Color" db:"color"`
}

// Для registry-handlers/get-vehicles-handler.go (список всех ТС)

type GetVehicleListItem struct {
	IdVehicle         int    `json:"IdVehicle" db:"id_vehicle"`
	LicensePlate      string `json:"LicensePlate" db:"license_plate"`
	VIN               string `json:"VIN" db:"vin"`
	Mark              string `json:"Mark" db:"mark"`
	Model             string `json:"Model" db:"model"`
	YearOfManufacture int    `json:"YearOfManufacture" db:"year_of_manufacture"`
	Color             string `json:"Color" db:"color"`
}

// Для registry-handlers/add-license-handler.go

type LicenseToAdd struct {
	IdDriver       int       `json:"IdDriver" db:"id_driver"`
	IssueDate      time.Time `json:"IssueDate" db:"issue_date"`
	ExpirationDate time.Time `json:"ExpirationDate" db:"expiration_date"`
	Category       string    `json:"Category" db:"category"`
}

// Для registry-handlers/update-license-handler.go

type LicenseToUpdate struct {
	IdDriverLicense int       `json:"IdDriverLicense" db:"id_driver_license"`
	IdDriver        int       `json:"IdDriver" db:"id_driver"`
	IssueDate       time.Time `json:"IssueDate" db:"issue_date"`
	ExpirationDate  time.Time `json:"ExpirationDate" db:"expiration_date"`
	Category        string    `json:"Category" db:"category"`
}

// Для registry-handlers/get-licenses-handler.go (список всех ВУ)

type GetLicenseListItem struct {
	IdDriverLicense int       `json:"IdDriverLicense" db:"id_driver_license"`
	IdDriver        int       `json:"IdDriver" db:"id_driver"`
	IssueDate       time.Time `json:"IssueDate" db:"issue_date"`
	ExpirationDate  time.Time `json:"ExpirationDate" db:"expiration_date"`
	Category        string    `json:"Category" db:"category"`
}

// Для registry-handlers/add-driving-handler.go

type DrivingToAdd struct {
	IdVehicle int `json:"IdVehicle" db:"id_vehicle"`
	IdDriver  int `json:"IdDriver" db:"id_driver"`
}

// Для registry-handlers/get-drivings-handler.go (список всех вождений)
// Ручек /api/drivings/get в утверждённом списке нет — если добавишь,
// эта модель пригодится для таблицы на register-drivings.html.

type GetDrivingListItem struct {
	IdVehicle           int    `json:"IdVehicle" db:"id_vehicle"`
	IdDriver            int    `json:"IdDriver" db:"id_driver"`
	DriverFIO           string `json:"DriverFIO" db:"fio"`
	VehicleLicensePlate string `json:"VehicleLicensePlate" db:"license_plate"`
}
