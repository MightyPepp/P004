package repository

import (
	"context"
	models "p004/internal/models"

	"github.com/jackc/pgx/v5"
)

type RegistryRepository struct {
	DBConn *pgx.Conn
}

func NewRegisterRepository(_DBConn *pgx.Conn) *RegistryRepository {
	return &RegistryRepository{
		DBConn: _DBConn,
	}
}

// Для RegisterDriver

func (r *RegistryRepository) RegisterDriver(drvToAdd models.DriverToAdd) (err error) {

	query := `
		INSERT INTO driver(fio, birthday, address, phone_number) VALUES
		($1, $2, $3, $4);
	`

	_, err = r.DBConn.Exec(context.Background(), query, drvToAdd.FIO, drvToAdd.Birthday, drvToAdd.Address, drvToAdd.PhoneNumber)
	if err != nil {
		return err
	}

	return nil
}

// Для RegisterVehicle

func (r *RegistryRepository) RegisterVehicle(vhclToAdd models.VehicleToAdd) (err error) {

	query := `
		INSERT INTO vehicle(license_plate, vin, mark, model, year_of_manufacture, color) VALUES
		($1, $2, $3, $4, $5, $6);
	`

	_, err = r.DBConn.Exec(
		context.Background(),
		query,
		vhclToAdd.LicensePlate,
		vhclToAdd.VIN,
		vhclToAdd.Mark,
		vhclToAdd.Model,
		vhclToAdd.YearOfManufacture,
		vhclToAdd.Color,
	)
	if err != nil {
		return err
	}

	return nil
}

// Для RegisterDriverLicense

func (r *RegistryRepository) RegisterDriverLicense(drvrLcnsToAdd models.DriverLicenseToAdd) (err error) {

	query := `
		INSERT INTO driver_license(id_driver, issue_date, expiration_date, category) VALUES
		($1, $2, $3, $4);
	`

	_, err = r.DBConn.Exec(
		context.Background(),
		query,
		drvrLcnsToAdd.IdDriver,
		drvrLcnsToAdd.IssueDate,
		drvrLcnsToAdd.ExpirationDate,
		drvrLcnsToAdd.Category,
	)
	if err != nil {
		return err
	}

	return nil
}

// Для RegistryDriving

func (r *RegistryRepository) RegisterDriving(drvngToAdd models.DrivingToAdd) (err error) {

	query := `
		INSERT INTO driving(id_vehicle, id_driver) VALUES
		($1, $2);
	`

	_, err = r.DBConn.Exec(
		context.Background(),
		query,
		drvngToAdd.IdVehicle,
		drvngToAdd.IdDriver,
	)
	if err != nil {
		return err
	}

	return nil
}
