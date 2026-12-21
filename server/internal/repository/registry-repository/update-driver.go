package registry_repository

import (
	"context"
	models "p004/internal/models"
)

func (r *RegistryRepository) UpdateDriver(drv models.DriverToUpdate) (err error) {
	query := `
		UPDATE driver
		SET
			fio = $1,
			birthday = $2,
			address = $3,
			phone_number = $4
		WHERE id_driver = $5;
	`

	_, err = r.DBConn.Exec(context.Background(), query,
		drv.FIO,
		drv.Birthday,
		drv.Address,
		drv.PhoneNumber,
		drv.IdDriver,
	)
	if err != nil {
		return err
	}

	return nil
}
