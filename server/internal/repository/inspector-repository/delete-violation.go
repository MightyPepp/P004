package inspector_repository

import (
	"context"
)

func (r *InspectorRepository) DeleteViolation(id int) (err error) {
	query := `
		DELETE FROM traffic_violation WHERE id_violation = $1;
	`

	_, err = r.DBConn.Exec(context.Background(), query, id)
	if err != nil {
		return err
	}

	return nil
}
