package inspector_repository

import (
	"context"
	models "p004/internal/models"
)

func (r *InspectorRepository) AddDiagram(accdntDgrm models.AccidentDiagramToAdd) (err error) {
	query := `
		INSERT INTO accident_diagram(id_accident, accident_description) VALUES
		($1, $2);
	`

	_, err = r.DBConn.Exec(
		context.Background(),
		query,
		accdntDgrm.IdAccident,
		accdntDgrm.AccidentDescription,
	)
	if err != nil {
		return err
	}

	return nil
}
