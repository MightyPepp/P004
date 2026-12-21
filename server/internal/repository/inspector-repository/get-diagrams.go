package inspector_repository

import (
	"context"
	models "p004/internal/models"

	"github.com/jackc/pgx/v5"
)

func (r *InspectorRepository) GetDiagrams() (diagrams []models.GetDiagramListItem, err error) {
	query := `
		SELECT
			accident_diagram.id_diagram,
			accident_diagram.id_accident,
			accident_diagram.accident_description
		FROM accident_diagram
		ORDER BY accident_diagram.id_diagram
	`

	rows, err := r.DBConn.Query(context.Background(), query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	diagrams, err = pgx.CollectRows(rows, pgx.RowToStructByName[models.GetDiagramListItem])
	if err != nil {
		return nil, err
	}

	return diagrams, nil
}
