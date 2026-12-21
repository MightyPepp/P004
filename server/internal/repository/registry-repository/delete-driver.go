package registry_repository

import (
	"context"
)

func (r *RegistryRepository) DeleteDriver(id int) (err error) {
	query := `
		DELETE FROM driver WHERE id_driver = $1;
	`

	_, err = r.DBConn.Exec(context.Background(), query, id)
	if err != nil {
		return err
	}

	return nil
}
