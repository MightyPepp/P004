package inspector_repository

import (
	"github.com/jackc/pgx/v5"
)

type InspectorRepository struct {
	DBConn *pgx.Conn
}

func NewInspectorRepository(_DBConn *pgx.Conn) *InspectorRepository {
	return &InspectorRepository{
		DBConn: _DBConn,
	}
}
