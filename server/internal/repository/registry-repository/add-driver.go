package registry_repository

import (
	"context"
	models "p004/internal/models"
)

func (r *RegistryRepository) AddDriver(drvToAdd models.DriverToAdd) (err error) {

	query := `
		INSERT INTO driver(fio, birthday, address, phone_number) VALUES
		($1, $2, $3, $4);
	`

	_, err = r.DBPool.Exec(context.Background(), query, drvToAdd.FIO, drvToAdd.Birthday, drvToAdd.Address, drvToAdd.PhoneNumber)
	if err != nil {
		return err
	}

	return nil
}
