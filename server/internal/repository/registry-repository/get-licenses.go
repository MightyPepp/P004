package registry_repository

import (
	"context"
	models "p004/internal/models"

	"github.com/jackc/pgx/v5"
)

func (r *RegistryRepository) GetLicenses() (licenses []models.GetLicenseListItem, err error) {
	query := `
		SELECT
			driver_license.id_driver_license,
			driver_license.id_driver,
			driver_license.issue_date,
			driver_license.expiration_date,
			driver_license.category
		FROM driver_license
		ORDER BY driver_license.id_driver_license
	`

	rows, err := r.DBConn.Query(context.Background(), query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	licenses, err = pgx.CollectRows(rows, pgx.RowToStructByName[models.GetLicenseListItem])
	if err != nil {
		return nil, err
	}

	return licenses, nil
}
