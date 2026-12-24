package registry_repository

import (
	"context"
)

func (r *RegistryRepository) DeleteVehicle(id int) (err error) {
	query := `
		DELETE FROM vehicle WHERE id_vehicle = $1;
	`

	_, err = r.DBPool.Exec(context.Background(), query, id)
	if err != nil {
		return err
	}

	return nil
}
