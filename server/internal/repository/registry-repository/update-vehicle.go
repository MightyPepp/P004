package registry_repository

import (
	"context"
	models "p004/internal/models"
)

func (r *RegistryRepository) UpdateVehicle(v models.VehicleToUpdate) (err error) {
	query := `
		UPDATE vehicle
		SET
			license_plate = $1,
			vin = $2,
			mark = $3,
			model = $4,
			year_of_manufacture = $5,
			color = $6
		WHERE id_vehicle = $7;
	`

	_, err = r.DBPool.Exec(context.Background(), query,
		v.LicensePlate,
		v.VIN,
		v.Mark,
		v.Model,
		v.YearOfManufacture,
		v.Color,
		v.IdVehicle,
	)
	if err != nil {
		return err
	}

	return nil
}
