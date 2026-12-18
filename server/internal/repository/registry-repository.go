package repository

import (
	"context"
	models "p004/internal/models"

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

// Для RegisterDriver

func (r *RegistryRepository) RegisterDriver(drvToAdd models.DriverToAdd) (err error) {

	query := `
		INSERT INTO driver(fio, birthday, address, phone_number) VALUES
		($1, $2, $3, $4);
	`

	_, err = r.DBConn.Exec(context.Background(), query, drvToAdd.FIO, drvToAdd.Birthday, drvToAdd.Address, drvToAdd.PhoneNumber)
	if err != nil {
		return err
	}

	return nil
}

// Для ___

// Для ___

// Для ___
