package driver_repository

import (
	"context"
	models "p004/internal/models"

	"github.com/jackc/pgx/v5"
)

func (r *DriverRepository) GetDriverLicenses(id int) (licenses []models.GetDriverLicense, err error) {
	query := `
		SELECT
			driver_license.id_driver_license,
			driver_license.id_driver,
			driver_license.issue_date,
			driver_license.expiration_date,
			driver_license.category
		FROM driver_license
		WHERE driver_license.id_driver = $1
		ORDER BY driver_license.issue_date DESC
	`

	rows, err := r.DBConn.Query(context.Background(), query, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	licenses, err = pgx.CollectRows(rows, pgx.RowToStructByName[models.GetDriverLicense])
	if err != nil {
		return nil, err
	}

	return licenses, nil
}
