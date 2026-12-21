package registry_repository

import (
	"github.com/jackc/pgx/v5"
)

type RegistryRepository struct {
	DBConn *pgx.Conn
}

func NewRegisterRepository(_DBConn *pgx.Conn) *RegistryRepository {
	return &RegistryRepository{
		DBConn: _DBConn,
	}
}
