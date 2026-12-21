package registry_repository

import (
	"context"
)

func (r *RegistryRepository) DeleteLicense(id int) (err error) {
	query := `
		DELETE FROM driver_license WHERE id_driver_license = $1;
	`

	_, err = r.DBConn.Exec(context.Background(), query, id)
	if err != nil {
		return err
	}

	return nil
}
