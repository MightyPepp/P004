package driver_repository

import (
	"context"
	models "p004/internal/models"

	"github.com/jackc/pgx/v5"
)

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
