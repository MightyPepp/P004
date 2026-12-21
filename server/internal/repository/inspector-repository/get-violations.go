package inspector_repository

import (
	"context"
	models "p004/internal/models"

	"github.com/jackc/pgx/v5"
)

func (r *InspectorRepository) GetViolations() (violations []models.GetViolationListItem, err error) {
	query := `
		SELECT
			traffic_violation.id_violation,
			traffic_violation.id_driver,
			traffic_violation.id_vehicle,
			traffic_violation.violation_date,
			traffic_violation.violation_time::text AS violation_time,
			traffic_violation.violation_location,
			traffic_violation.violation_type,
			traffic_violation.fine_amount,
			driver.fio,
			vehicle.license_plate
		FROM traffic_violation
		JOIN driver ON traffic_violation.id_driver = driver.id_driver
		JOIN vehicle ON traffic_violation.id_vehicle = vehicle.id_vehicle
		ORDER BY traffic_violation.violation_date DESC, traffic_violation.violation_time DESC
	`

	rows, err := r.DBConn.Query(context.Background(), query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	violations, err = pgx.CollectRows(rows, pgx.RowToStructByName[models.GetViolationListItem])
	if err != nil {
		return nil, err
	}

	return violations, nil
}
