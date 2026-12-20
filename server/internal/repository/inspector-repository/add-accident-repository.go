package inspector_repository

import (
	"context"
	models "p004/internal/models"
)

func (r *InspectorRepository) AddAccident(trffcAccdnt models.TrafficAccidentToAdd) (err error) {
	query := `
		INSERT INTO traffic_accident(accident_date, accident_time, accident_location, accident_description) VALUES
		($1, CAST($2 AS TIME), $3, $4);
	`

	_, err = r.DBConn.Exec(
		context.Background(),
		query,
		trffcAccdnt.AccidentDate,
		trffcAccdnt.AccidentTime,
		trffcAccdnt.AccidentLocation,
		trffcAccdnt.AccidentDescription,
	)
	if err != nil {
		return err
	}

	return nil
}
