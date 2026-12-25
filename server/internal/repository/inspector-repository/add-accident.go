package inspector_repository

import (
	"context"
	models "p004/internal/models"
)

func (r *InspectorRepository) AddAccident(trffcAccdnt models.AccidentToAdd) (id int, err error) {
	query := `
		INSERT INTO traffic_accident(accident_date, accident_time, accident_location, accident_description) VALUES
		($1, CAST($2 AS TIME), $3, $4)
		RETURNING id_accident;
	`

	err = r.DBPool.QueryRow(
		context.Background(),
		query,
		trffcAccdnt.AccidentDate,
		trffcAccdnt.AccidentTime,
		trffcAccdnt.AccidentLocation,
		trffcAccdnt.AccidentDescription,
	).Scan(&id)
	if err != nil {
		return -1, err
	}

	return id, nil
}
