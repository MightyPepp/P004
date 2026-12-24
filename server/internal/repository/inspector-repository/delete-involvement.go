package inspector_repository

import (
	"context"
)

func (r *InspectorRepository) DeleteInvolvement(id int) (err error) {
	query := `
		DELETE FROM accident_involvement WHERE id_involvement = $1;
	`

	_, err = r.DBPool.Exec(context.Background(), query, id)
	if err != nil {
		return err
	}

	return nil
}
