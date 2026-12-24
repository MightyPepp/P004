package driver_repository

import (
	"github.com/jackc/pgx/v5/pgxpool"
)

type DriverRepository struct {
	DBPool *pgxpool.Pool
}

func NewDriverRepository(_DBPool *pgxpool.Pool) *DriverRepository {
	return &DriverRepository{
		DBPool: _DBPool,
	}
}
