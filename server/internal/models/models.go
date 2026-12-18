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

type DriverToAdd struct {
	FIO         string    `json:"FIO" db:"fio"`
	Birthday    time.Time `json:"Birthday" db:"birthday"`
	Address     string    `json:"Address" db:"address"`
	PhoneNumber string    `json:"PhoneNumber" db:"phone_number"`
}
