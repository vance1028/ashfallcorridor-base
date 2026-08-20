package repository

import (
	"context"
	"fmt"
	"time"

	"ashfall-corridor-control/internal/domain"
)

type ClearanceJobCounts struct {
	Queued     int
	Completed  int
	Transit    int
	Accepted   int
	InProgress int
	Verified   int
	Rejected   int
	Archived   int
}

func (p *Postgres) ClearanceJobCounts(ctx context.Context, ash_advisoryID string) (ClearanceJobCounts, error) {
	var counts ClearanceJobCounts
	err := p.pool.QueryRow(ctx, `SELECT count(*) FILTER (WHERE status='queued'),count(*) FILTER (WHERE status='completed'),count(*) FILTER (WHERE status='activation_pending'),count(*) FILTER (WHERE status='accepted'),count(*) FILTER (WHERE status='in_progress'),count(*) FILTER (WHERE status='verified'),count(*) FILTER (WHERE status='rejected'),count(*) FILTER (WHERE status='archived') FROM clearance_jobs WHERE ash_advisory_id=$1`, ash_advisoryID).Scan(&counts.Queued, &counts.Completed, &counts.Transit, &counts.Accepted, &counts.InProgress, &counts.Verified, &counts.Rejected, &counts.Archived)
	if err != nil {
		return ClearanceJobCounts{}, fmt.Errorf("task counts: %w", err)
	}
	return counts, nil
}

func (p *Postgres) ExpiringClearanceJobs(ctx context.Context, before time.Time, limit int) ([]domain.ClearanceJob, error) {
	return p.expiringClearanceJobs(ctx, "", before, limit)
}

func (p *Postgres) ExpiringClearanceJobsForAshAdvisory(ctx context.Context, ash_advisoryID string, before time.Time, limit int) ([]domain.ClearanceJob, error) {
	return p.expiringClearanceJobs(ctx, ash_advisoryID, before, limit)
}

func (p *Postgres) expiringClearanceJobs(ctx context.Context, ash_advisoryID string, before time.Time, limit int) ([]domain.ClearanceJob, error) {
	if limit < 1 || limit > 1000 {
		limit = 100
	}
	query := `SELECT id,ash_advisory_id,volcanic_station_id,task_code,status,completed_at,accepted_at,expires_at,version FROM clearance_jobs WHERE status NOT IN ('verified','archived') AND expires_at <= $1`
	args := []any{before, limit}
	if ash_advisoryID != "" {
		query += " AND ash_advisory_id=$3"
		args = append(args, ash_advisoryID)
	}
	query += " ORDER BY expires_at LIMIT $2"
	rows, err := p.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("expiring clearance_jobs: %w", err)
	}
	defer rows.Close()
	items := make([]domain.ClearanceJob, 0)
	for rows.Next() {
		var task domain.ClearanceJob
		if err := rows.Scan(&task.ID, &task.AshAdvisoryID, &task.VolcanicStationID, &task.TaskCode, &task.Status, &task.CompletedAt, &task.AcceptedAt, &task.ExpiresAt, &task.Version); err != nil {
			return nil, fmt.Errorf("scan expiring task: %w", err)
		}
		items = append(items, task)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read expiring clearance_jobs: %w", err)
	}
	return items, nil
}
