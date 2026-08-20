package repository

import (
	"context"
	"fmt"

	"ashfall-corridor-control/internal/domain"
)

type AshAdvisoryFilter struct {
	Status domain.AshAdvisoryStatus
	Search string
	Limit  int
	Offset int
}

func (p *Postgres) ListAshAdvisories(ctx context.Context, filter AshAdvisoryFilter) ([]domain.AshAdvisory, int, error) {
	if filter.Limit < 1 || filter.Limit > 100 {
		filter.Limit = 50
	}
	if filter.Offset < 0 {
		filter.Offset = 0
	}
	where := "WHERE TRUE"
	args := []any{filter.Limit, filter.Offset}
	if filter.Status != "" {
		args = append(args, filter.Status)
		where += fmt.Sprintf(" AND status=$%d", len(args))
	}
	if filter.Search != "" {
		args = append(args, "%"+filter.Search+"%")
		where += fmt.Sprintf(" AND (code ILIKE $%d OR name ILIKE $%d)", len(args), len(args))
	}
	rows, err := p.pool.Query(ctx, fmt.Sprintf(`SELECT id,code,name,status,timezone,starts_at,ends_at,version,created_by FROM ash_advisories %s ORDER BY starts_at DESC LIMIT $1 OFFSET $2`, where), args...)
	if err != nil {
		return nil, 0, fmt.Errorf("list cases: %w", err)
	}
	defer rows.Close()
	items := make([]domain.AshAdvisory, 0)
	for rows.Next() {
		var item domain.AshAdvisory
		if err := rows.Scan(&item.ID, &item.Code, &item.Name, &item.Status, &item.Timezone, &item.StartsAt, &item.EndsAt, &item.Version, &item.CreatedBy); err != nil {
			return nil, 0, fmt.Errorf("scan ash_advisory: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	countArgs := args[2:]
	countWhere := "WHERE TRUE"
	if filter.Status != "" {
		countWhere += " AND status=$1"
	}
	if filter.Search != "" {
		index := 1
		if filter.Status != "" {
			index = 2
		}
		countWhere += fmt.Sprintf(" AND (code ILIKE $%d OR name ILIKE $%d)", index, index)
	}
	var total int
	if err := p.pool.QueryRow(ctx, "SELECT count(*) FROM ash_advisories "+countWhere, countArgs...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count cases: %w", err)
	}
	return items, total, nil
}

func (p *Postgres) ListAshAdvisoryVolcanicStations(ctx context.Context, ash_advisoryID string) ([]domain.VolcanicStation, error) {
	rows, err := p.pool.Query(ctx, `SELECT id,ash_advisory_id,code,airspace_lane,required_successes,completed_installs FROM volcanic_stations WHERE ash_advisory_id=$1 ORDER BY code`, ash_advisoryID)
	if err != nil {
		return nil, fmt.Errorf("list ash_advisory volcanic_stations: %w", err)
	}
	defer rows.Close()
	items := make([]domain.VolcanicStation, 0)
	for rows.Next() {
		var item domain.VolcanicStation
		if err := rows.Scan(&item.ID, &item.AshAdvisoryID, &item.Code, &item.AirspaceLane, &item.RequiredSuccesses, &item.Completed); err != nil {
			return nil, fmt.Errorf("scan volcanic_station: %w", err)
		}
		items = append(items, item)
	}
	return items, rows.Err()
}
