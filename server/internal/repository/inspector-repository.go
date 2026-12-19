package repository

import (
	"context"
	models "p004/internal/models"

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

// Для RegisterTrafficViolation

func (r *InspectorRepository) RegisterTrafficViolation(trffcVltn models.RegisterTrafficViolation) (err error) {
	query := `
		INSERT INTO traffic_violation(id_driver, id_vehicle, violation_date, violation_time, violation_location, violation_type, fine_amount) VALUES
		($1, $2, $3, CAST($4 AS TIME), $5, $6, $7);
	`

	_, err = r.DBConn.Exec(
		context.Background(),
		query,
		trffcVltn.IdDriver,
		trffcVltn.IdVehicle,
		trffcVltn.ViolationDate,
		trffcVltn.ViolationTime,
		trffcVltn.ViolationLocation,
		trffcVltn.ViolationType,
		trffcVltn.FineAmount,
	)
	if err != nil {
		return err
	}

	return nil
}

// Для RegisterTrafficAccident

func (r *InspectorRepository) RegisterTrafficAccident(trffcAccdnt models.TrafficAccidentToAdd) (err error) {
	query := `
		INSERT INTO traffic_accident(accident_date, accident_time, accident_location, accident_description) VALUES
		($1, CAST($2 AS TIME), $3, $4);
	`

	_, err = r.DBConn.Exec(
		context.Background(),
		query,
		trffcAccdnt.AccidentDate,
		trffcAccdnt.AccidentTime,
		trffcAccdnt.AccidentLocation,
		trffcAccdnt.AccidentDescription,
	)
	if err != nil {
		return err
	}

	return nil
}

// Для RegisterAccidentDiagram

func (r *InspectorRepository) RegisterAccidentDiagram(accdntDgrm models.AccidentDiagramToAdd) (err error) {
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

// Для RegisterAccidentInvolvement

func (r *InspectorRepository) RegisterAccidentInvolvement(accdntInvlvmnt models.AccidentInvolvementToAdd) (err error) {
	query := `
		INSERT INTO accident_involvement(id_accident, id_driver, id_vehicle, damage_degree, culpability) VALUES
		($1, $2, $3, $4, $5);
	`

	_, err = r.DBConn.Exec(
		context.Background(),
		query,
		accdntInvlvmnt.IdAccident,
		accdntInvlvmnt.IdDriver,
		accdntInvlvmnt.IdVehicle,
		accdntInvlvmnt.DamageDegree,
		accdntInvlvmnt.Culpability,
	)
	if err != nil {
		return err
	}

	return nil
}
