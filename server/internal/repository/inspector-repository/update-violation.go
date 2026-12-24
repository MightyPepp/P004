package inspector_repository

import (
	"context"
	models "p004/internal/models"
)

func (r *InspectorRepository) UpdateViolation(v models.ViolationToUpdate) (err error) {
	query := `
		UPDATE traffic_violation
		SET
			id_driver = $1,
			id_vehicle = $2,
			violation_date = $3,
			violation_time = $4,
			violation_location = $5,
			violation_type = $6,
			fine_amount = $7
		WHERE id_violation = $8;
	`

	_, err = r.DBPool.Exec(context.Background(), query,
		v.IdDriver,
		v.IdVehicle,
		v.ViolationDate,
		v.ViolationTime,
		v.ViolationLocation,
		v.ViolationType,
		v.FineAmount,
		v.IdViolation,
	)
	if err != nil {
		return err
	}

	return nil
}
