package driver_repository

import (
	"context"
	models "p004/internal/models"

	"github.com/jackc/pgx/v5"
)

func (r *DriverRepository) GetViolations(id int) (violations []models.GetDriverViolation, err error) {
	query := `
		SELECT
			traffic_violation.id_violation,
			traffic_violation.violation_date,
			traffic_violation.violation_time::text AS violation_time,
			traffic_violation.violation_location,
			traffic_violation.violation_type,
			traffic_violation.fine_amount,
			vehicle.license_plate
		FROM traffic_violation
		JOIN vehicle ON traffic_violation.id_vehicle = vehicle.id_vehicle
		WHERE traffic_violation.id_driver = $1
		ORDER BY traffic_violation.violation_date DESC, traffic_violation.violation_time DESC
	`

	rows, err := r.DBPool.Query(context.Background(), query, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	violations, err = pgx.CollectRows(rows, pgx.RowToStructByName[models.GetDriverViolation])
	if err != nil {
		return nil, err
	}

	return violations, nil
}
