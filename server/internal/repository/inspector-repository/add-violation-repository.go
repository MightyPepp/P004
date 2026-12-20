package inspector_repository

import (
	"context"
	models "p004/internal/models"
)

func (r *InspectorRepository) AddViolation(trffcVltn models.RegisterTrafficViolation) (err error) {
	query := `
		INSERT INTO traffic_violation(id_driver, id_vehicle, violation_date, violation_time, violation_location, violation_type, fine_amount) VALUES
		($1, $2, $3, CAST($4 AS TIME), $5, $6, $7);
	`

	_, err = r.DBConn.Exec(
		context.Background(),
		query,
		trffcVltn.IdDriver,
		trffcVltn.IdVehicle,
		trffcVltn.ViolationDate,
		trffcVltn.ViolationTime,
		trffcVltn.ViolationLocation,
		trffcVltn.ViolationType,
		trffcVltn.FineAmount,
	)
	if err != nil {
		return err
	}

	return nil
}
