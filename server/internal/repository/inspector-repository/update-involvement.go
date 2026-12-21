package inspector_repository

import (
	"context"
	models "p004/internal/models"
)

func (r *InspectorRepository) UpdateInvolvement(i models.InvolvementToUpdate) (err error) {
	query := `
		UPDATE accident_involvement
		SET
			id_accident = $1,
			id_driver = $2,
			id_vehicle = $3,
			damage_degree = $4,
			culpability = $5
		WHERE id_involvement = $6;
	`

	_, err = r.DBConn.Exec(context.Background(), query,
		i.IdAccident,
		i.IdDriver,
		i.IdVehicle,
		i.DamageDegree,
		i.Culpability,
		i.IdInvolvement,
	)
	if err != nil {
		return err
	}

	return nil
}
