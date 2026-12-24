package registry_repository

import (
	"context"
	models "p004/internal/models"
)

func (r *RegistryRepository) UpdateLicense(l models.LicenseToUpdate) (err error) {
	query := `
		UPDATE driver_license
		SET
			id_driver = $1,
			issue_date = $2,
			expiration_date = $3,
			category = $4
		WHERE id_driver_license = $5;
	`

	_, err = r.DBPool.Exec(context.Background(), query,
		l.IdDriver,
		l.IssueDate,
		l.ExpirationDate,
		l.Category,
		l.IdDriverLicense,
	)
	if err != nil {
		return err
	}

	return nil
}
