package driver_repository

import (
	"context"
	models "p004/internal/models"

	"github.com/jackc/pgx/v5"
)

func (r *DriverRepository) GetAccident(id int) (tv models.GetTrafficAccident, err error) {

	query := `
		SELECT
			accident_date,
			accident_time,
			accident_location,
			accident_description
		FROM traffic_accident
		WHERE id_accident = $1
	`

	rows, err := r.DBConn.Query(context.Background(), query, id)
	if err != nil {
		return tv, err
	}

	tv, err = pgx.CollectOneRow(rows, pgx.RowToStructByName[models.GetTrafficAccident])
	if err != nil {
		return tv, err
	}

	return tv, nil
}
