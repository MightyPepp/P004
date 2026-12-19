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

func (r *DriverRepository) GetTrafficViolation(id models.TrafficViolationId) (tv models.GetTrafficViolation, err error) {

	query := `
		SELECT
			traffic_violation.violation_date,
			traffic_violation.violation_location,
			traffic_violation.violation_type,
			driver.fio,
			vehicle.license_plate
		FROM traffic_violation
		JOIN driver ON traffic_violation.id_driver = driver.id_driver
		JOIN vehicle ON traffic_violation.id_vehicle = vehicle.id_vehicle
		WHERE id_violation = $1
	`

	rows, err := r.DBConn.Query(context.Background(), query, id)
	if err != nil {
		return tv, err
	}

	tv, err = pgx.CollectOneRow(rows, pgx.RowToStructByName[models.GetTrafficViolation])
	if err != nil {
		return tv, err
	}

	return tv, nil
}

// Для GetTrafficAccident

func (r *DriverRepository) GetTrafficAccident(id int) (tv models.GetTrafficAccident, err error) {

	query := `
		SELECT
			accident_date,
			accident_time,
			accident_location,
			accident_description
		FROM traffic_accident
		WHERE id_accident = $1
	`

	rows, err := r.DBConn.Query(context.Background(), query, id)
	if err != nil {
		return tv, err
	}

	tv, err = pgx.CollectOneRow(rows, pgx.RowToStructByName[models.GetTrafficAccident])
	if err != nil {
		return tv, err
	}

	return tv, nil
}

// Для GetDriverLicense

func (r *DriverRepository) GetDriverLicense(id int) (tv models.GetDriverLicense, err error) {

	query := `
		SELECT
			id_driver,
			issue_date,
			expiration_date,
			category
		FROM driver_license
		WHERE id_driver_license = $1
	`

	rows, err := r.DBConn.Query(context.Background(), query, id)
	if err != nil {
		return tv, err
	}

	tv, err = pgx.CollectOneRow(rows, pgx.RowToStructByName[models.GetDriverLicense])
	if err != nil {
		return tv, err
	}

	return tv, nil
}

// Для GetVehicle

func (r *DriverRepository) GetVehicle(id int) (tv models.GetVehicle, err error) {

	query := `
		SELECT
			license_plate,
			vin,
			mark,
			model,
			year_of_manufacture,
			color
		FROM vehicle
		WHERE id_vehicle = $1
	`

	rows, err := r.DBConn.Query(context.Background(), query, id)
	if err != nil {
		return tv, err
	}

	tv, err = pgx.CollectOneRow(rows, pgx.RowToStructByName[models.GetVehicle])
	if err != nil {
		return tv, err
	}

	return tv, nil
}
