package repository

import (
	"github.com/jackc/pgx/v5"
)

type DriverRepository struct {
	DBConn *pgx.Conn
}

func NewDriverRepository(_DBConn *pgx.Conn) *DriverRepository {
	return &DriverRepository{
		DBConn: _DBConn,
	}
}

// Для GetTrafficViolation

// Для GetTrafficAccident

// Для GetDriverLicense

// Для GetVehicle
