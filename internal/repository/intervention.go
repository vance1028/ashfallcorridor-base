package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"ashfall-corridor-control/internal/domain"
	"github.com/jackc/pgx/v5"
)

func (p *Postgres) CloseAshIncident(ctx context.Context, id string, now time.Time) error {
	return closeAshIncident(ctx, p.pool, id, now)
}
func (t *transaction) CloseAshIncident(ctx context.Context, id string, now time.Time) error {
	return closeAshIncident(ctx, t.tx, id, now)
}

func (p *Postgres) GetAshIncident(ctx context.Context, id string) (domain.AshIncident, error) {
	var d domain.AshIncident
	err := p.pool.QueryRow(ctx, `SELECT id,clearance_job_id,kind,status,reason,due_at,closed_at FROM ash_incidents WHERE id=$1`, id).Scan(&d.ID, &d.ClearanceJobID, &d.Kind, &d.Status, &d.Reason, &d.DueAt, &d.ClosedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.AshIncident{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.AshIncident{}, fmt.Errorf("get safety_alert: %w", err)
	}
	return d, nil
}

func closeAshIncident(ctx context.Context, q sqler, id string, now time.Time) error {
	result, err := q.Exec(ctx, `UPDATE ash_incidents SET status='closed',closed_at=$1 WHERE id=$2 AND status IN ('open','in_progress')`, now, id)
	if err != nil {
		return fmt.Errorf("close safety_alert: %w", err)
	}
	if result.RowsAffected() != 1 {
		return domain.ErrConflict
	}
	return nil
}

func (p *Postgres) MarkAshIncidentInProgress(ctx context.Context, id string) error {
	return markAshIncidentInProgress(ctx, p.pool, id)
}

func (t *transaction) MarkAshIncidentInProgress(ctx context.Context, id string) error {
	return markAshIncidentInProgress(ctx, t.tx, id)
}

func markAshIncidentInProgress(ctx context.Context, q sqler, id string) error {
	result, err := q.Exec(ctx, `UPDATE ash_incidents SET status='in_progress' WHERE id=$1 AND status='open'`, id)
	if err != nil {
		return fmt.Errorf("mark safety_alert in progress: %w", err)
	}
	if result.RowsAffected() != 1 {
		return domain.ErrConflict
	}
	return nil
}
