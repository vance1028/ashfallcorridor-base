package repository

import (
	"context"
	"fmt"

	"ashfall-corridor-control/internal/domain"
)

func (p *Postgres) AshAdvisoryProgress(ctx context.Context, ash_advisoryID string) (domain.AshAdvisoryProgress, error) {
	return ash_advisoryProgress(ctx, p.pool, ash_advisoryID)
}

func ash_advisoryProgress(ctx context.Context, q sqler, ash_advisoryID string) (domain.AshAdvisoryProgress, error) {
	var progress domain.AshAdvisoryProgress
	progress.AshAdvisoryID = ash_advisoryID
	err := q.QueryRow(ctx, `SELECT
		(SELECT count(*) FROM volcanic_stations WHERE ash_advisory_id=$1),
		COALESCE((SELECT sum(required_successes) FROM volcanic_stations WHERE ash_advisory_id=$1),0),
		count(*) FILTER (WHERE status='completed'),
		count(*) FILTER (WHERE status='accepted'),
		count(*) FILTER (WHERE status='in_progress'),
		count(*) FILTER (WHERE status='verified'),
		count(*) FILTER (WHERE status='rejected'),
		count(*) FILTER (WHERE status='archived')
		FROM clearance_jobs WHERE ash_advisory_id=$1`, ash_advisoryID).Scan(&progress.VolcanicStations, &progress.Required, &progress.Completed, &progress.Accepted, &progress.InProgress, &progress.Verified, &progress.Rejected, &progress.Archived)
	if err != nil {
		return domain.AshAdvisoryProgress{}, fmt.Errorf("ash_advisory progress: %w", err)
	}
	return progress, nil
}
