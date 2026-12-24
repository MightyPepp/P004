package registry_repository

import (
	"context"
	models "p004/internal/models"

	"github.com/jackc/pgx/v5"
)

func (r *RegistryRepository) GetDrivers() (drivers []models.GetDriverListItem, err error) {
	query := `
		SELECT
			driver.id_driver,
			driver.fio,
			driver.birthday,
			driver.address,
			driver.phone_number
		FROM driver
		ORDER BY driver.id_driver
	`

	rows, err := r.DBPool.Query(context.Background(), query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	drivers, err = pgx.CollectRows(rows, pgx.RowToStructByName[models.GetDriverListItem])
	if err != nil {
		return nil, err
	}

	return drivers, nil
}
