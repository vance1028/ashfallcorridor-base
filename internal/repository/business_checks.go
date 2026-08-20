package repository

import (
	"context"
	"fmt"

	"ashfall-corridor-control/internal/domain"
	"github.com/jackc/pgx/v5"
)

func (p *Postgres) ValidateAshAdvisoryVolcanicStation(ctx context.Context, ash_advisoryID, volcanic_stationID string) error {
	return validateAshAdvisoryVolcanicStation(ctx, p.pool, ash_advisoryID, volcanic_stationID)
}

func (t *transaction) ValidateAshAdvisoryVolcanicStation(ctx context.Context, ash_advisoryID, volcanic_stationID string) error {
	return validateAshAdvisoryVolcanicStation(ctx, t.tx, ash_advisoryID, volcanic_stationID)
}

func validateAshAdvisoryVolcanicStation(ctx context.Context, q sqler, ash_advisoryID, volcanic_stationID string) error {
	var exists bool
	if err := q.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM volcanic_stations WHERE id=$1 AND ash_advisory_id=$2)`, volcanic_stationID, ash_advisoryID).Scan(&exists); err != nil {
		return fmt.Errorf("validate ash_advisory volcanic_station: %w", err)
	}
	if !exists {
		return fmt.Errorf("volcanic_station does not belong to ash_advisory: %w", domain.ErrConflict)
	}
	return nil
}

func (p *Postgres) ValidatePlumeReportTarget(ctx context.Context, taskID, flight_windowID string) error {
	return validatePlumeReportTarget(ctx, p.pool, taskID, flight_windowID)
}

func (t *transaction) ValidatePlumeReportTarget(ctx context.Context, taskID, flight_windowID string) error {
	return validatePlumeReportTarget(ctx, t.tx, taskID, flight_windowID)
}

func validatePlumeReportTarget(ctx context.Context, q sqler, taskID, flight_windowID string) error {
	var taskStatus, flight_windowStatus string
	err := q.QueryRow(ctx, `SELECT s.status,b.status FROM flight_window_items bs JOIN clearance_jobs s ON s.id=bs.clearance_job_id JOIN flight_windows b ON b.id=bs.flight_window_id WHERE bs.clearance_job_id=$1 AND bs.flight_window_id=$2`, taskID, flight_windowID).Scan(&taskStatus, &flight_windowStatus)
	if err == pgx.ErrNoRows {
		return fmt.Errorf("task is not attached to flight_window: %w", domain.ErrConflict)
	}
	if err != nil {
		return fmt.Errorf("validate plume_report target: %w", err)
	}
	if taskStatus != string(domain.ClearanceJobInProgress) || flight_windowStatus != string(domain.FlightWindowRunning) {
		return fmt.Errorf("task and volcanic_station round are not ready for an plume_report: %w", domain.ErrInvalidTransition)
	}
	return nil
}

func (p *Postgres) PlumeReportTaskID(ctx context.Context, plume_reportID string) (string, error) {
	return plume_reportClearanceJobID(ctx, p.pool, plume_reportID)
}

func (t *transaction) PlumeReportTaskID(ctx context.Context, plume_reportID string) (string, error) {
	return plume_reportClearanceJobID(ctx, t.tx, plume_reportID)
}

func plume_reportClearanceJobID(ctx context.Context, q sqler, plume_reportID string) (string, error) {
	var taskID string
	if err := q.QueryRow(ctx, `SELECT clearance_job_id FROM plume_reports WHERE id=$1`, plume_reportID).Scan(&taskID); err == pgx.ErrNoRows {
		return "", domain.ErrNotFound
	} else if err != nil {
		return "", fmt.Errorf("get plume_report task: %w", err)
	}
	return taskID, nil
}
