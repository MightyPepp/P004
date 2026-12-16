package models

import (
	"time"
)

type DriverId int

type TrafficViolation struct {
	ViolationDate       time.Time `json:"ViolationDate"`
	ViolationLocation   string    `json:"ViolationLocation"`
	ViolationType       string    `json:"ViolationType"`
	DriverFIO           string    `json:"DriverFIO"`
	VehicleLicensePlate string    `json:"VehicleLicensePlate"`
}
