package driver_repository

import (
	"context"
	models "p004/internal/models"

	"github.com/jackc/pgx/v5"
)

func (r *DriverRepository) GetDriverVehicles(id int) (vehicles []models.GetDriverVehicle, err error) {
	query := `
		SELECT
			vehicle.id_vehicle,
			vehicle.license_plate,
			vehicle.vin,
			vehicle.mark,
			vehicle.model,
			vehicle.year_of_manufacture,
			COALESCE(vehicle.color, '') AS color
		FROM vehicle
		JOIN driving ON driving.id_vehicle = vehicle.id_vehicle
		WHERE driving.id_driver = $1
		ORDER BY vehicle.id_vehicle
	`

	rows, err := r.DBPool.Query(context.Background(), query, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	vehicles, err = pgx.CollectRows(rows, pgx.RowToStructByName[models.GetDriverVehicle])
	if err != nil {
		return nil, err
	}

	return vehicles, nil
}
