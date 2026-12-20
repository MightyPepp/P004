package driver_repository

import (
	"context"
	models "p004/internal/models"

	"github.com/jackc/pgx/v5"
)

func (r *DriverRepository) GetViolation(id models.TrafficViolationId) (tv models.GetTrafficViolation, err error) {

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
