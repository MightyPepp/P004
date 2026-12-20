package inspector_repository

import (
	"context"
	models "p004/internal/models"
)

func (r *InspectorRepository) AddInvolvement(accdntInvlvmnt models.AccidentInvolvementToAdd) (err error) {
	query := `
		INSERT INTO accident_involvement(id_accident, id_driver, id_vehicle, damage_degree, culpability) VALUES
		($1, $2, $3, $4, $5);
	`

	_, err = r.DBConn.Exec(
		context.Background(),
		query,
		accdntInvlvmnt.IdAccident,
		accdntInvlvmnt.IdDriver,
		accdntInvlvmnt.IdVehicle,
		accdntInvlvmnt.DamageDegree,
		accdntInvlvmnt.Culpability,
	)
	if err != nil {
		return err
	}

	return nil
}
