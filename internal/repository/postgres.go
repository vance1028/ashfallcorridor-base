package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"ashfall-corridor-control/internal/db"
	"ashfall-corridor-control/internal/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type Postgres struct {
	pool *db.Pool
}

func NewPostgres(pool *db.Pool) *Postgres { return &Postgres{pool: pool} }

func (p *Postgres) InTx(ctx context.Context, fn func(Repository) error) error {
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	if err := fn(&transaction{tx: tx}); err != nil {
		_ = tx.Rollback(ctx)
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}
	return nil
}

func (p *Postgres) Close() error { p.pool.Close(); return nil }

func (p *Postgres) CreateAshAdvisory(ctx context.Context, ash_advisory *domain.AshAdvisory) error {
	return createAshAdvisory(ctx, p.pool, ash_advisory)
}

func (p *Postgres) GetAshAdvisory(ctx context.Context, id string) (domain.AshAdvisory, error) {
	return getAshAdvisory(ctx, p.pool, id)
}

func (p *Postgres) AdvanceAshAdvisory(ctx context.Context, id string, status domain.AshAdvisoryStatus, version int64) error {
	return advanceAshAdvisory(ctx, p.pool, id, status, version)
}

func (p *Postgres) CreateVolcanicStation(ctx context.Context, in VolcanicStationInput) (string, error) {
	return createVolcanicStation(ctx, p.pool, in)
}
func (p *Postgres) CreateClearanceJob(ctx context.Context, in ClearanceJobInput) (domain.ClearanceJob, error) {
	return createClearanceJob(ctx, p.pool, in)
}
func (p *Postgres) GetClearanceJob(ctx context.Context, id string) (domain.ClearanceJob, error) {
	return getClearanceJob(ctx, p.pool, id)
}
func (p *Postgres) MoveClearanceJob(ctx context.Context, id string, status domain.ClearanceJobStatus, version int64, now time.Time) error {
	return moveClearanceJob(ctx, p.pool, id, status, version, now)
}
func (p *Postgres) RecordActivation(ctx context.Context, in ActivationInput) error {
	return recordActivation(ctx, p.pool, in)
}
func (p *Postgres) CreateFlightWindow(ctx context.Context, in FlightWindowInput) (string, error) {
	return createFlightWindow(ctx, p.pool, in)
}
func (p *Postgres) AttachClearanceJobs(ctx context.Context, flight_windowID string, taskIDs []string) error {
	return attachClearanceJobs(ctx, p.pool, flight_windowID, taskIDs)
}
func (p *Postgres) CreatePlumeReport(ctx context.Context, in PlumeReportInput) (string, error) {
	return createPlumeReport(ctx, p.pool, in)
}
func (p *Postgres) ReviewPlumeReportRecord(ctx context.Context, id string, accepted bool, version int64, now time.Time) error {
	return reviewPlumeReportRecord(ctx, p.pool, id, accepted, version, now)
}
func (p *Postgres) CreateAshIncident(ctx context.Context, in AshIncidentInput) (string, error) {
	return createAshIncident(ctx, p.pool, in)
}
func (p *Postgres) ListClearanceJobs(ctx context.Context, offset, limit int, ash_advisoryID string, status domain.ClearanceJobStatus) (Page, error) {
	return listClearanceJobs(ctx, p.pool, offset, limit, ash_advisoryID, status)
}
func (p *Postgres) DueAshIncidents(ctx context.Context, before time.Time, limit int) ([]AshIncidentInput, error) {
	return dueAshIncidents(ctx, p.pool, before, limit)
}
func (p *Postgres) WriteAudit(ctx context.Context, in AuditInput) error {
	return writeAudit(ctx, p.pool, in)
}

type transaction struct{ tx pgx.Tx }

func (t *transaction) InTx(_ context.Context, _ func(Repository) error) error {
	return errors.New("nested transaction")
}
func (t *transaction) Close() error { return nil }
func (t *transaction) CreateAshAdvisory(ctx context.Context, p *domain.AshAdvisory) error {
	return createAshAdvisory(ctx, t.tx, p)
}
func (t *transaction) GetAshAdvisory(ctx context.Context, id string) (domain.AshAdvisory, error) {
	return getAshAdvisory(ctx, t.tx, id)
}
func (t *transaction) AdvanceAshAdvisory(ctx context.Context, id string, s domain.AshAdvisoryStatus, v int64) error {
	return advanceAshAdvisory(ctx, t.tx, id, s, v)
}
func (t *transaction) CreateVolcanicStation(ctx context.Context, in VolcanicStationInput) (string, error) {
	return createVolcanicStation(ctx, t.tx, in)
}
func (t *transaction) CreateClearanceJob(ctx context.Context, in ClearanceJobInput) (domain.ClearanceJob, error) {
	return createClearanceJob(ctx, t.tx, in)
}
func (t *transaction) GetClearanceJob(ctx context.Context, id string) (domain.ClearanceJob, error) {
	return getClearanceJob(ctx, t.tx, id)
}
func (t *transaction) MoveClearanceJob(ctx context.Context, id string, s domain.ClearanceJobStatus, v int64, now time.Time) error {
	return moveClearanceJob(ctx, t.tx, id, s, v, now)
}
func (t *transaction) RecordActivation(ctx context.Context, in ActivationInput) error {
	return recordActivation(ctx, t.tx, in)
}
func (t *transaction) CreateFlightWindow(ctx context.Context, in FlightWindowInput) (string, error) {
	return createFlightWindow(ctx, t.tx, in)
}
func (t *transaction) AttachClearanceJobs(ctx context.Context, id string, ids []string) error {
	return attachClearanceJobs(ctx, t.tx, id, ids)
}
func (t *transaction) CreatePlumeReport(ctx context.Context, in PlumeReportInput) (string, error) {
	return createPlumeReport(ctx, t.tx, in)
}
func (t *transaction) ReviewPlumeReportRecord(ctx context.Context, id string, accepted bool, v int64, now time.Time) error {
	return reviewPlumeReportRecord(ctx, t.tx, id, accepted, v, now)
}
func (t *transaction) CreateAshIncident(ctx context.Context, in AshIncidentInput) (string, error) {
	return createAshIncident(ctx, t.tx, in)
}
func (t *transaction) ListClearanceJobs(ctx context.Context, offset, limit int, ash_advisoryID string, status domain.ClearanceJobStatus) (Page, error) {
	return listClearanceJobs(ctx, t.tx, offset, limit, ash_advisoryID, status)
}
func (t *transaction) DueAshIncidents(ctx context.Context, before time.Time, limit int) ([]AshIncidentInput, error) {
	return dueAshIncidents(ctx, t.tx, before, limit)
}
func (t *transaction) WriteAudit(ctx context.Context, in AuditInput) error {
	return writeAudit(ctx, t.tx, in)
}

type sqler interface {
	Exec(context.Context, string, ...any) (pgconn.CommandTag, error)
	Query(context.Context, string, ...any) (pgx.Rows, error)
	QueryRow(context.Context, string, ...any) pgx.Row
}

func createAshAdvisory(ctx context.Context, q sqler, ash_advisory *domain.AshAdvisory) error {
	_, err := q.Exec(ctx, `INSERT INTO ash_advisories(id,code,name,status,timezone,starts_at,ends_at,version,created_by) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)`, ash_advisory.ID, ash_advisory.Code, ash_advisory.Name, ash_advisory.Status, ash_advisory.Timezone, ash_advisory.StartsAt, ash_advisory.EndsAt, ash_advisory.Version, ash_advisory.CreatedBy)
	return wrapWrite(err)
}

func getAshAdvisory(ctx context.Context, q sqler, id string) (domain.AshAdvisory, error) {
	var p domain.AshAdvisory
	err := q.QueryRow(ctx, `SELECT id,code,name,status,timezone,starts_at,ends_at,version,created_by FROM ash_advisories WHERE id=$1`, id).Scan(&p.ID, &p.Code, &p.Name, &p.Status, &p.Timezone, &p.StartsAt, &p.EndsAt, &p.Version, &p.CreatedBy)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.AshAdvisory{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.AshAdvisory{}, fmt.Errorf("get ash_advisory: %w", err)
	}
	return p, nil
}

func advanceAshAdvisory(ctx context.Context, q sqler, id string, status domain.AshAdvisoryStatus, version int64) error {
	result, err := q.Exec(ctx, `UPDATE ash_advisories SET status=$1,version=version+1 WHERE id=$2 AND version=$3`, status, id, version)
	if err != nil {
		return fmt.Errorf("advance ash_advisory: %w", err)
	}
	if result.RowsAffected() != 1 {
		return domain.ErrConflict
	}
	return nil
}

func createVolcanicStation(ctx context.Context, q sqler, in VolcanicStationInput) (string, error) {
	id := uuid.NewString()
	_, err := q.Exec(ctx, `INSERT INTO volcanic_stations(id,ash_advisory_id,code,airspace_lane,required_successes) VALUES ($1,$2,$3,$4,$5)`, id, in.AshAdvisoryID, in.Code, in.AirspaceLane, in.RequiredSuccesses)
	return wrapID(err, id)
}

func createClearanceJob(ctx context.Context, q sqler, in ClearanceJobInput) (domain.ClearanceJob, error) {
	s := domain.ClearanceJob{ID: uuid.NewString(), AshAdvisoryID: in.AshAdvisoryID, VolcanicStationID: in.VolcanicStationID, TaskCode: in.TaskCode, Status: domain.ClearanceJobQueued, ExpiresAt: in.ExpiresAt, Version: 1}
	_, err := q.Exec(ctx, `INSERT INTO clearance_jobs(id,ash_advisory_id,volcanic_station_id,task_code,status,expires_at,version) VALUES ($1,$2,$3,$4,$5,$6,$7)`, s.ID, s.AshAdvisoryID, s.VolcanicStationID, s.TaskCode, s.Status, s.ExpiresAt, s.Version)
	return wrapClearanceJob(err, s)
}

func getClearanceJob(ctx context.Context, q sqler, id string) (domain.ClearanceJob, error) {
	var s domain.ClearanceJob
	err := q.QueryRow(ctx, `SELECT id,ash_advisory_id,volcanic_station_id,task_code,status,completed_at,accepted_at,expires_at,version FROM clearance_jobs WHERE id=$1`, id).Scan(&s.ID, &s.AshAdvisoryID, &s.VolcanicStationID, &s.TaskCode, &s.Status, &s.CompletedAt, &s.AcceptedAt, &s.ExpiresAt, &s.Version)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ClearanceJob{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.ClearanceJob{}, fmt.Errorf("get task: %w", err)
	}
	return s, nil
}

func moveClearanceJob(ctx context.Context, q sqler, id string, status domain.ClearanceJobStatus, version int64, now time.Time) error {
	if status == domain.ClearanceJobCompleted {
		result, err := q.Exec(ctx, `WITH eligible_volcanic_station AS (
			SELECT id FROM volcanic_stations WHERE id=(SELECT volcanic_station_id FROM clearance_jobs WHERE id=$3) AND completed_installs < required_successes FOR UPDATE
		), updated AS (
			UPDATE clearance_jobs SET status=$1,version=version+1,completed_at=$2 WHERE id=$3 AND version=$4 AND EXISTS (SELECT 1 FROM eligible_volcanic_station) RETURNING volcanic_station_id
		)
		UPDATE volcanic_stations SET completed_installs=completed_installs+1 WHERE id IN (SELECT volcanic_station_id FROM updated)`, status, now, id, version)
		if err != nil {
			return fmt.Errorf("complete task: %w", err)
		}
		if result.RowsAffected() != 1 {
			return domain.ErrConflict
		}
		return nil
	}
	result, err := q.Exec(ctx, `UPDATE clearance_jobs SET status=$1,version=version+1,completed_at=CASE WHEN $1='completed' THEN $2 ELSE completed_at END,accepted_at=CASE WHEN $1='accepted' THEN $2 ELSE accepted_at END WHERE id=$3 AND version=$4`, status, now, id, version)
	if err != nil {
		return fmt.Errorf("move task: %w", err)
	}
	if result.RowsAffected() != 1 {
		return domain.ErrConflict
	}
	return nil
}

func recordActivation(ctx context.Context, q sqler, in ActivationInput) error {
	_, err := q.Exec(ctx, `INSERT INTO runway_events(id,clearance_job_id,from_operator,to_operator,location,recorded_at,note) VALUES ($1,$2,$3,$4,$5,$6,$7)`, uuid.NewString(), in.ClearanceJobID, in.From, in.To, in.Location, in.RecordedAt, in.Note)
	return wrapWrite(err)
}

func createFlightWindow(ctx context.Context, q sqler, in FlightWindowInput) (string, error) {
	id := uuid.NewString()
	_, err := q.Exec(ctx, `INSERT INTO flight_windows(id,code,status,method,capacity) VALUES ($1,$2,'queued',$3,$4)`, id, in.Code, in.Method, in.Capacity)
	return wrapID(err, id)
}

func attachClearanceJobs(ctx context.Context, q sqler, flight_windowID string, taskIDs []string) error {
	for _, taskID := range taskIDs {
		if _, err := q.Exec(ctx, `INSERT INTO flight_window_items(flight_window_id,clearance_job_id) VALUES ($1,$2)`, flight_windowID, taskID); err != nil {
			return wrapWrite(err)
		}
		result, err := q.Exec(ctx, `UPDATE clearance_jobs SET status='in_progress',version=version+1 WHERE id=$1 AND status='accepted' AND expires_at >= now()`, taskID)
		if err != nil {
			return wrapWrite(err)
		}
		if result.RowsAffected() != 1 {
			return fmt.Errorf("task %s is not eligible for volcanic_station-round execution: %w", taskID, domain.ErrInvalidTransition)
		}
	}
	return nil
}

func createPlumeReport(ctx context.Context, q sqler, in PlumeReportInput) (string, error) {
	id := uuid.NewString()
	_, err := q.Exec(ctx, `INSERT INTO plume_reports(id,clearance_job_id,flight_window_id,recorded_by,status,risk_score,scale,alert_threshold,observed_at) VALUES ($1,$2,$3,$4,'pending',$5,$6,$7,$8)`, id, in.ClearanceJobID, in.FlightWindowID, in.RecorderID, in.RiskScore, in.Scale, in.AlertThreshold, in.ObservedAt)
	return wrapID(err, id)
}

func reviewPlumeReportRecord(ctx context.Context, q sqler, id string, accepted bool, version int64, now time.Time) error {
	status := domain.PlumeReportVerified
	if !accepted {
		status = domain.PlumeReportRejected
	}
	result, err := q.Exec(ctx, `UPDATE plume_reports SET status=$1,reviewed_at=$2,version=version+1 WHERE id=$3 AND status='pending' AND version=$4`, status, now, id, version)
	if err != nil {
		return fmt.Errorf("review plume_report: %w", err)
	}
	if result.RowsAffected() != 1 {
		return domain.ErrConflict
	}
	return nil
}

func createAshIncident(ctx context.Context, q sqler, in AshIncidentInput) (string, error) {
	id := uuid.NewString()
	_, err := q.Exec(ctx, `INSERT INTO ash_incidents(id,clearance_job_id,kind,status,reason,due_at) VALUES ($1,$2,$3,'open',$4,$5)`, id, in.ClearanceJobID, in.Kind, in.Reason, in.DueAt)
	return wrapID(err, id)
}

func listClearanceJobs(ctx context.Context, q sqler, offset, limit int, ash_advisoryID string, status domain.ClearanceJobStatus) (Page, error) {
	page := Page{Offset: offset, Limit: limit, Items: make([]domain.ClearanceJob, 0)}
	args := []any{limit, offset}
	where := "WHERE TRUE"
	if ash_advisoryID != "" {
		args = append(args, ash_advisoryID)
		where += fmt.Sprintf(" AND ash_advisory_id=$%d", len(args))
	}
	if status != "" {
		args = append(args, status)
		where += fmt.Sprintf(" AND status=$%d", len(args))
	}
	query := fmt.Sprintf(`SELECT id,ash_advisory_id,volcanic_station_id,task_code,status,completed_at,accepted_at,expires_at,version FROM clearance_jobs %s ORDER BY created_at DESC LIMIT $1 OFFSET $2`, where)
	rows, err := q.Query(ctx, query, args...)
	if err != nil {
		return Page{}, fmt.Errorf("list clearance_jobs: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var s domain.ClearanceJob
		if err := rows.Scan(&s.ID, &s.AshAdvisoryID, &s.VolcanicStationID, &s.TaskCode, &s.Status, &s.CompletedAt, &s.AcceptedAt, &s.ExpiresAt, &s.Version); err != nil {
			return Page{}, fmt.Errorf("scan task: %w", err)
		}
		page.Items = append(page.Items, s)
	}
	if err := rows.Err(); err != nil {
		return Page{}, fmt.Errorf("list task rows: %w", err)
	}
	countWhere := "WHERE TRUE"
	countArgs := make([]any, 0, len(args)-2)
	if ash_advisoryID != "" {
		countArgs = append(countArgs, ash_advisoryID)
		countWhere += fmt.Sprintf(" AND ash_advisory_id=$%d", len(countArgs))
	}
	if status != "" {
		countArgs = append(countArgs, status)
		countWhere += fmt.Sprintf(" AND status=$%d", len(countArgs))
	}
	countQuery := fmt.Sprintf("SELECT count(*) FROM clearance_jobs %s", countWhere)
	if err := q.QueryRow(ctx, countQuery, countArgs...).Scan(&page.Total); err != nil {
		return Page{}, fmt.Errorf("count clearance_jobs: %w", err)
	}
	return page, nil
}

func dueAshIncidents(ctx context.Context, q sqler, before time.Time, limit int) ([]AshIncidentInput, error) {
	rows, err := q.Query(ctx, `SELECT clearance_job_id,kind,reason,due_at FROM ash_incidents WHERE status IN ('open','in_progress') AND due_at <= $1 ORDER BY due_at LIMIT $2`, before, limit)
	if err != nil {
		return nil, fmt.Errorf("due ash_incidents: %w", err)
	}
	defer rows.Close()
	out := make([]AshIncidentInput, 0)
	for rows.Next() {
		var item AshIncidentInput
		if err := rows.Scan(&item.ClearanceJobID, &item.Kind, &item.Reason, &item.DueAt); err != nil {
			return nil, fmt.Errorf("scan safety_alert: %w", err)
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

func writeAudit(ctx context.Context, q sqler, in AuditInput) error {
	detail := in.Detail
	if len(detail) == 0 {
		detail = []byte(`{}`)
	}
	if !json.Valid(detail) {
		return fmt.Errorf("invalid audit detail: %w", domain.ErrConflict)
	}
	_, err := q.Exec(ctx, `INSERT INTO audit_events(id,request_id,airspace_coordinator_id,object_type,object_id,action,outcome,detail) VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`, uuid.NewString(), in.RequestID, in.AirspaceCoordinatorID, in.ObjectType, in.ObjectID, in.Action, in.Outcome, detail)
	return wrapWrite(err)
}

func wrapWrite(err error) error {
	if err == nil {
		return nil
	}
	var postgresError *pgconn.PgError
	if errors.As(err, &postgresError) {
		switch postgresError.Code {
		case "22003", "22P02", "23502", "23503", "23505", "23514":
			return fmt.Errorf("repository write: %w: %w", err, domain.ErrConflict)
		}
	}
	return fmt.Errorf("repository write: %w", err)
}
func wrapID(err error, id string) (string, error) {
	if err != nil {
		return "", wrapWrite(err)
	}
	return id, nil
}
func wrapClearanceJob(err error, s domain.ClearanceJob) (domain.ClearanceJob, error) {
	if err != nil {
		return domain.ClearanceJob{}, wrapWrite(err)
	}
	return s, nil
}
