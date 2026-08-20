package repository

import (
	"context"
	"errors"
	"fmt"

	"ashfall-corridor-control/internal/domain"
	"github.com/jackc/pgx/v5"
)

func (p *Postgres) CreateAirspaceCoordinator(ctx context.Context, airspace_coordinator domain.AirspaceCoordinator) error {
	return createAirspaceCoordinator(ctx, p.pool, airspace_coordinator)
}
func (t *transaction) CreateAirspaceCoordinator(ctx context.Context, airspace_coordinator domain.AirspaceCoordinator) error {
	return createAirspaceCoordinator(ctx, t.tx, airspace_coordinator)
}

func (p *Postgres) GetAirspaceCoordinator(ctx context.Context, id string) (domain.AirspaceCoordinator, error) {
	return getAirspaceCoordinator(ctx, p.pool, id)
}
func (t *transaction) GetAirspaceCoordinator(ctx context.Context, id string) (domain.AirspaceCoordinator, error) {
	return getAirspaceCoordinator(ctx, t.tx, id)
}

func createAirspaceCoordinator(ctx context.Context, q sqler, airspace_coordinator domain.AirspaceCoordinator) error {
	if err := airspace_coordinator.Validate(); err != nil {
		return err
	}
	_, err := q.Exec(ctx, `INSERT INTO airspace_coordinators(id,name,role) VALUES ($1,$2,$3)`, airspace_coordinator.ID, airspace_coordinator.Name, airspace_coordinator.Role)
	return wrapWrite(err)
}

func getAirspaceCoordinator(ctx context.Context, q sqler, id string) (domain.AirspaceCoordinator, error) {
	var airspace_coordinator domain.AirspaceCoordinator
	err := q.QueryRow(ctx, `SELECT id,name,role FROM airspace_coordinators WHERE id=$1`, id).Scan(&airspace_coordinator.ID, &airspace_coordinator.Name, &airspace_coordinator.Role)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.AirspaceCoordinator{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.AirspaceCoordinator{}, fmt.Errorf("get airspace_coordinator: %w", err)
	}
	return airspace_coordinator, nil
}
