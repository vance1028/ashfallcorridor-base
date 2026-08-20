package repository

import (
	"context"
	"fmt"

	"ashfall-corridor-control/internal/domain"
)

func (p *Postgres) StartFlightWindow(ctx context.Context, id string, version int64) error {
	return changeFlightWindow(ctx, p.pool, id, domain.FlightWindowRunning, version)
}
func (p *Postgres) CompleteFlightWindow(ctx context.Context, id string, version int64) error {
	return changeFlightWindow(ctx, p.pool, id, domain.FlightWindowCompleted, version)
}
func (p *Postgres) CancelFlightWindow(ctx context.Context, id string, version int64) error {
	return changeFlightWindow(ctx, p.pool, id, domain.FlightWindowCancelled, version)
}
func (t *transaction) StartFlightWindow(ctx context.Context, id string, version int64) error {
	return changeFlightWindow(ctx, t.tx, id, domain.FlightWindowRunning, version)
}
func (t *transaction) CompleteFlightWindow(ctx context.Context, id string, version int64) error {
	return changeFlightWindow(ctx, t.tx, id, domain.FlightWindowCompleted, version)
}
func (t *transaction) CancelFlightWindow(ctx context.Context, id string, version int64) error {
	return changeFlightWindow(ctx, t.tx, id, domain.FlightWindowCancelled, version)
}

func changeFlightWindow(ctx context.Context, q sqler, id string, status domain.FlightWindowStatus, version int64) error {
	if status == domain.FlightWindowCancelled {
		var changed int
		err := q.QueryRow(ctx, `WITH changed AS (
			UPDATE flight_windows SET status='cancelled',version=version+1,completed_at=now()
			WHERE id=$1 AND version=$2 AND status IN ('queued','running')
			AND NOT EXISTS (SELECT 1 FROM plume_reports WHERE flight_window_id=$1)
			RETURNING id
		), restored AS (
			UPDATE clearance_jobs s SET status='accepted',version=version+1
			FROM flight_window_items bs, changed
			WHERE bs.flight_window_id=changed.id AND s.id=bs.clearance_job_id AND s.status='in_progress'
			RETURNING s.id
		)
		SELECT count(*) FROM changed`, id, version).Scan(&changed)
		if err != nil {
			return fmt.Errorf("cancel flight_window: %w", err)
		}
		if changed != 1 {
			return domain.ErrConflict
		}
		return nil
	}
	allowedFrom := []string{}
	switch status {
	case domain.FlightWindowRunning:
		allowedFrom = []string{string(domain.FlightWindowQueued)}
	case domain.FlightWindowCompleted:
		allowedFrom = []string{string(domain.FlightWindowRunning)}
	default:
		return domain.ErrInvalidTransition
	}
	result, err := q.Exec(ctx, `UPDATE flight_windows SET status=$1,version=version+1,started_at=CASE WHEN $1='running' THEN now() ELSE started_at END,completed_at=CASE WHEN $1='completed' THEN now() ELSE completed_at END
		WHERE id=$2 AND version=$3 AND status=ANY($4)
		AND ($1 <> 'completed' OR NOT EXISTS (
			SELECT 1 FROM flight_window_items bs
			LEFT JOIN plume_reports r ON r.flight_window_id=bs.flight_window_id AND r.clearance_job_id=bs.clearance_job_id
			WHERE bs.flight_window_id=$2 AND (r.id IS NULL OR r.status='pending')
		))`, status, id, version, allowedFrom)
	if err != nil {
		return fmt.Errorf("change flight_window: %w", err)
	}
	if result.RowsAffected() != 1 {
		return domain.ErrConflict
	}
	return nil
}
