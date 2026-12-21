package inspector_repository

import (
	"context"
	models "p004/internal/models"
)

func (r *InspectorRepository) UpdateDiagram(d models.DiagramToUpdate) (err error) {
	query := `
		UPDATE accident_diagram
		SET
			id_accident = $1,
			accident_description = $2
		WHERE id_diagram = $3;
	`

	_, err = r.DBConn.Exec(context.Background(), query,
		d.IdAccident,
		d.AccidentDescription,
		d.IdDiagram,
	)
	if err != nil {
		return err
	}

	return nil
}
