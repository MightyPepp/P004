package inspector_repository

import (
	"context"
	models "p004/internal/models"

	"github.com/jackc/pgx/v5"
)

func (r *InspectorRepository) GetDiagram(id int) (diagram models.GetDiagram, err error) {
	query := `
		SELECT
			accident_diagram.id_diagram,
			accident_diagram.id_accident,
			accident_diagram.accident_description
		FROM accident_diagram
		WHERE accident_diagram.id_accident = $1
	`

	rows, err := r.DBPool.Query(context.Background(), query, id)
	if err != nil {
		return diagram, err
	}
	defer rows.Close()

	diagram, err = pgx.CollectOneRow(rows, pgx.RowToStructByName[models.GetDiagram])
	if err != nil {
		return diagram, err
	}

	return diagram, nil
}
