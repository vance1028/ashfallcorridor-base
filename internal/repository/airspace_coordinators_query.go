package repository

import (
	"context"
	"fmt"

	"ashfall-corridor-control/internal/domain"
)

func (p *Postgres) ListAirspaceCoordinators(ctx context.Context, role domain.AirspaceCoordinatorRole, limit, offset int) ([]domain.AirspaceCoordinator, int, error) {
	if limit < 1 || limit > 100 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}
	args := []any{limit, offset}
	where := "WHERE TRUE"
	if role != "" {
		args = append(args, role)
		where += fmt.Sprintf(" AND role=$%d", len(args))
	}
	rows, err := p.pool.Query(ctx, fmt.Sprintf(`SELECT id,name,role FROM airspace_coordinators %s ORDER BY name LIMIT $1 OFFSET $2`, where), args...)
	if err != nil {
		return nil, 0, fmt.Errorf("list airspace_coordinators: %w", err)
	}
	defer rows.Close()
	items := make([]domain.AirspaceCoordinator, 0)
	for rows.Next() {
		var item domain.AirspaceCoordinator
		if err := rows.Scan(&item.ID, &item.Name, &item.Role); err != nil {
			return nil, 0, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	var total int
	countArgs := args[2:]
	countWhere := "WHERE TRUE"
	if role != "" {
		countWhere += " AND role=$1"
	}
	if err := p.pool.QueryRow(ctx, "SELECT count(*) FROM airspace_coordinators "+countWhere, countArgs...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count airspace_coordinators: %w", err)
	}
	return items, total, nil
}

func (p *Postgres) RenameAirspaceCoordinator(ctx context.Context, id, name string) error {
	return renameAirspaceCoordinator(ctx, p.pool, id, name)
}

func (t *transaction) RenameAirspaceCoordinator(ctx context.Context, id, name string) error {
	return renameAirspaceCoordinator(ctx, t.tx, id, name)
}

func renameAirspaceCoordinator(ctx context.Context, q sqler, id, name string) error {
	result, err := q.Exec(ctx, `UPDATE airspace_coordinators SET name=$1 WHERE id=$2`, name, id)
	if err != nil {
		return fmt.Errorf("rename airspace_coordinator: %w", err)
	}
	if result.RowsAffected() != 1 {
		return domain.ErrNotFound
	}
	return nil
}
