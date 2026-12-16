package dto

import "time"

// Для GetTrafficViolation

type ReqGetTrafficViolation struct {
	DriverId string `json:"DriverId"`
}

type RespGetTrafficViolation struct {
	ViolationDate       time.Time `json:"ViolationDate"`
	ViolationLocation   string    `json:"ViolationLocation"`
	ViolationType       string    `json:"ViolationType"`
	DriverFIO           string    `json:"DriverFIO"`
	VehicleLicensePlate string    `json:"VehicleLicensePlate"`
}

// Для GetTrafficAccident

// Для GetDriverLicense

// Для GetVehicle
