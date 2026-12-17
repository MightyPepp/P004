package repository

import (
	"context"
	models "p004/internal/models"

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

func (r *DriverRepository) GetTrafficViolation(id models.DriverId) (tv models.TrafficViolation, err error) {

	// Заглушка вместо похода в базу
	// tv.ViolationDate = time.Now()
	// tv.ViolationLocation = "TestLocation"
	// tv.ViolationType = "TestType"
	// tv.DriverFIO = "TestFIO"
	// tv.VehicleLicensePlate = "ВО777Р"

	// Тут должен быть поход в базу!
	err = r.DBConn.QueryRow(context.Background(), "select violation_location from traffic_violation where id_violation = $1", id).Scan(&tv.ViolationLocation)
	if err != nil {
		return tv, err
	}

	return tv, nil
}

// Для GetTrafficAccident

// Для GetDriverLicense

// Для GetVehicle
