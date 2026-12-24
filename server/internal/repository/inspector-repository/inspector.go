package inspector_repository

import (
	"github.com/jackc/pgx/v5/pgxpool"
)

type InspectorRepository struct {
	DBPool *pgxpool.Pool
}

func NewInspectorRepository(_DBPool *pgxpool.Pool) *InspectorRepository {
	return &InspectorRepository{
		DBPool: _DBPool,
	}
}
