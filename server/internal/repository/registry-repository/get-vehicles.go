package registry_repository

import (
	"context"
	models "p004/internal/models"

	"github.com/jackc/pgx/v5"
)

func (r *RegistryRepository) GetVehicles() (vehicles []models.GetVehicleListItem, err error) {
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
		ORDER BY vehicle.id_vehicle
	`

	rows, err := r.DBConn.Query(context.Background(), query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	vehicles, err = pgx.CollectRows(rows, pgx.RowToStructByName[models.GetVehicleListItem])
	if err != nil {
		return nil, err
	}

	return vehicles, nil
}
