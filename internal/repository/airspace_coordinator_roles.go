package repository

import (
	"context"
	"fmt"

	"ashfall-corridor-control/internal/domain"
)

func (p *Postgres) ChangeAirspaceCoordinatorRole(ctx context.Context, id string, role domain.AirspaceCoordinatorRole) error {
	if err := (domain.AirspaceCoordinator{ID: id, Name: "valid", Role: role}).Validate(); err != nil {
		return err
	}
	result, err := p.pool.Exec(ctx, `UPDATE airspace_coordinators SET role=$1 WHERE id=$2`, role, id)
	if err != nil {
		return fmt.Errorf("change airspace_coordinator role: %w", err)
	}
	if result.RowsAffected() != 1 {
		return domain.ErrNotFound
	}
	return nil
}

func (p *Postgres) AirspaceCoordinatorsForRole(ctx context.Context, role domain.AirspaceCoordinatorRole) ([]domain.AirspaceCoordinator, error) {
	rows, err := p.pool.Query(ctx, `SELECT id,name,role FROM airspace_coordinators WHERE role=$1 ORDER BY name`, role)
	if err != nil {
		return nil, fmt.Errorf("airspace_coordinators for role: %w", err)
	}
	defer rows.Close()
	items := make([]domain.AirspaceCoordinator, 0)
	for rows.Next() {
		var item domain.AirspaceCoordinator
		if err := rows.Scan(&item.ID, &item.Name, &item.Role); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}
