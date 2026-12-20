package registry_repository

import (
	"context"
	models "p004/internal/models"
)

func (r *RegistryRepository) AddVehicle(vhclToAdd models.VehicleToAdd) (err error) {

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
