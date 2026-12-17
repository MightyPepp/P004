package models

import (
	"time"
)

type DriverId int

type TrafficViolationId int

type TrafficViolation struct {
	ViolationDate       time.Time `json:"ViolationDate" db:"violation_date"`
	ViolationLocation   string    `json:"ViolationLocation" db:"violation_location"`
	ViolationType       string    `json:"ViolationType" db:"violation_type"`
	DriverFIO           string    `json:"DriverFIO" db:"fio"`
	VehicleLicensePlate string    `json:"VehicleLicensePlate" db:"license_plate"`
}
