package registry_repository

import (
	"context"
	models "p004/internal/models"
)

func (r *RegistryRepository) AddDriving(drvngToAdd models.DrivingToAdd) (err error) {

	query := `
		INSERT INTO driving(id_vehicle, id_driver) VALUES
		($1, $2);
	`

	_, err = r.DBPool.Exec(
		context.Background(),
		query,
		drvngToAdd.IdVehicle,
		drvngToAdd.IdDriver,
	)
	if err != nil {
		return err
	}

	return nil
}
