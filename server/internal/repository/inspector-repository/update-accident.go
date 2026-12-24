package inspector_repository

import (
	"context"
	models "p004/internal/models"
)

func (r *InspectorRepository) UpdateAccident(a models.AccidentToUpdate) (err error) {
	query := `
		UPDATE traffic_accident
		SET
			accident_date = $1,
			accident_time = $2,
			accident_location = $3,
			accident_description = $4
		WHERE id_accident = $5;
	`

	_, err = r.DBPool.Exec(context.Background(), query,
		a.AccidentDate,
		a.AccidentTime,
		a.AccidentLocation,
		a.AccidentDescription,
		a.IdAccident,
	)
	if err != nil {
		return err
	}

	return nil
}
