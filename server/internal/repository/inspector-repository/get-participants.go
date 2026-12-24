package inspector_repository

import (
	"context"
	models "p004/internal/models"

	"github.com/jackc/pgx/v5"
)

func (r *InspectorRepository) GetParticipants(id int) (participants []models.GetParticipant, err error) {
	query := `
		SELECT
			accident_involvement.id_involvement,
			accident_involvement.id_accident,
			accident_involvement.id_driver,
			accident_involvement.id_vehicle,
			COALESCE(accident_involvement.damage_degree, '') AS damage_degree,
			accident_involvement.culpability,
			driver.fio,
			vehicle.license_plate
		FROM accident_involvement
		JOIN driver ON accident_involvement.id_driver = driver.id_driver
		JOIN vehicle ON accident_involvement.id_vehicle = vehicle.id_vehicle
		WHERE accident_involvement.id_accident = $1
		ORDER BY accident_involvement.id_involvement
	`

	rows, err := r.DBPool.Query(context.Background(), query, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	participants, err = pgx.CollectRows(rows, pgx.RowToStructByName[models.GetParticipant])
	if err != nil {
		return nil, err
	}

	return participants, nil
}
