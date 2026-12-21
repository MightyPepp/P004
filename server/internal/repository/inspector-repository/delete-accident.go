package inspector_repository

import (
	"context"
)

func (r *InspectorRepository) DeleteAccident(id int) (err error) {
	query := `
		DELETE FROM traffic_accident WHERE id_accident = $1;
	`

	_, err = r.DBConn.Exec(context.Background(), query, id)
	if err != nil {
		return err
	}

	return nil
}
