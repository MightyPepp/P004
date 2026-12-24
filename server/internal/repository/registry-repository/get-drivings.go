package registry_repository

import (
	"context"
	models "p004/internal/models"

	"github.com/jackc/pgx/v5"
)

func (r *RegistryRepository) GetDrivings() (drivings []models.GetDrivingListItem, err error) {
	query := `
		SELECT
			driving.id_vehicle,
			driving.id_driver,
			driver.fio,
			vehicle.license_plate
		FROM driving
		JOIN driver ON driving.id_driver = driver.id_driver
		JOIN vehicle ON driving.id_vehicle = vehicle.id_vehicle
		ORDER BY driving.id_driver, driving.id_vehicle
	`

	rows, err := r.DBPool.Query(context.Background(), query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	drivings, err = pgx.CollectRows(rows, pgx.RowToStructByName[models.GetDrivingListItem])
	if err != nil {
		return nil, err
	}

	return drivings, nil
}
