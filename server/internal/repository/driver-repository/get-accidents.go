package driver_repository

import (
	"context"
	models "p004/internal/models"

	"github.com/jackc/pgx/v5"
)

func (r *DriverRepository) GetDriverAccidents(id int) (accidents []models.GetDriverAccident, err error) {
	query := `
		SELECT
			traffic_accident.id_accident,
			traffic_accident.accident_date,
			traffic_accident.accident_time::text AS accident_time,
			traffic_accident.accident_location,
			traffic_accident.accident_description,
			accident_involvement.damage_degree,
			accident_involvement.culpability
		FROM traffic_accident
		JOIN accident_involvement ON accident_involvement.id_accident = traffic_accident.id_accident
		WHERE accident_involvement.id_driver = $1
		ORDER BY traffic_accident.accident_date DESC, traffic_accident.accident_time DESC
	`

	rows, err := r.DBPool.Query(context.Background(), query, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	accidents, err = pgx.CollectRows(rows, pgx.RowToStructByName[models.GetDriverAccident])
	if err != nil {
		return nil, err
	}

	return accidents, nil
}
