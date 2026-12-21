package inspector_repository

import (
	"context"
	models "p004/internal/models"

	"github.com/jackc/pgx/v5"
)

func (r *InspectorRepository) GetAccidents() (accidents []models.GetAccidentListItem, err error) {
	query := `
		SELECT
			traffic_accident.id_accident,
			traffic_accident.accident_date,
			traffic_accident.accident_time::text AS accident_time,
			traffic_accident.accident_location,
			COALESCE(traffic_accident.accident_description, '') AS accident_description
		FROM traffic_accident
		ORDER BY traffic_accident.accident_date DESC, traffic_accident.accident_time DESC
	`

	rows, err := r.DBConn.Query(context.Background(), query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	accidents, err = pgx.CollectRows(rows, pgx.RowToStructByName[models.GetAccidentListItem])
	if err != nil {
		return nil, err
	}

	return accidents, nil
}
