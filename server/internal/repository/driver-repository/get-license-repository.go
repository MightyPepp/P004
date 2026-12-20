package driver_repository

import (
	"context"
	models "p004/internal/models"

	"github.com/jackc/pgx/v5"
)

func (r *DriverRepository) GetLicense(id int) (tv models.GetDriverLicense, err error) {

	query := `
		SELECT
			id_driver,
			issue_date,
			expiration_date,
			category
		FROM driver_license
		WHERE id_driver_license = $1
	`

	rows, err := r.DBConn.Query(context.Background(), query, id)
	if err != nil {
		return tv, err
	}

	tv, err = pgx.CollectOneRow(rows, pgx.RowToStructByName[models.GetDriverLicense])
	if err != nil {
		return tv, err
	}

	return tv, nil
}
