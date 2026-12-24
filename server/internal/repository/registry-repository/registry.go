package registry_repository

import (
	"github.com/jackc/pgx/v5/pgxpool"
)

type RegistryRepository struct {
	DBPool *pgxpool.Pool
}

func NewRegisterRepository(_DBPool *pgxpool.Pool) *RegistryRepository {
	return &RegistryRepository{
		DBPool: _DBPool,
	}
}
