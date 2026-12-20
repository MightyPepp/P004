package registry_repository

import (
	"context"
	models "p004/internal/models"
)

func (r *RegistryRepository) AddLicense(drvrLcnsToAdd models.DriverLicenseToAdd) (err error) {

	query := `
		INSERT INTO driver_license(id_driver, issue_date, expiration_date, category) VALUES
		($1, $2, $3, $4);
	`

	_, err = r.DBConn.Exec(
		context.Background(),
		query,
		drvrLcnsToAdd.IdDriver,
		drvrLcnsToAdd.IssueDate,
		drvrLcnsToAdd.ExpirationDate,
		drvrLcnsToAdd.Category,
	)
	if err != nil {
		return err
	}

	return nil
}
