package inspector_repository

import (
	"context"
)

func (r *InspectorRepository) DeleteDiagram(id int) (err error) {
	query := `
		DELETE FROM accident_diagram WHERE id_diagram = $1;
	`

	_, err = r.DBConn.Exec(context.Background(), query, id)
	if err != nil {
		return err
	}

	return nil
}
