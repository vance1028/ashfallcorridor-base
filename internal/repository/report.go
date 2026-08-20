package repository

import (
	"context"
	"fmt"
	"time"

	"ashfall-corridor-control/internal/domain"
)

func (p *Postgres) OpenAshIncidentCount(ctx context.Context, ash_advisoryID string) (int, error) {
	var count int
	if err := p.pool.QueryRow(ctx, `SELECT count(*) FROM ash_incidents d JOIN clearance_jobs s ON s.id=d.clearance_job_id WHERE s.ash_advisory_id=$1 AND d.status IN ('open','in_progress')`, ash_advisoryID).Scan(&count); err != nil {
		return 0, fmt.Errorf("open safety_alert count: %w", err)
	}
	return count, nil
}

func (p *Postgres) ComplianceReport(ctx context.Context, ash_advisoryID string, now time.Time) (domain.ComplianceReport, error) {
	progress, err := p.AshAdvisoryProgress(ctx, ash_advisoryID)
	if err != nil {
		return domain.ComplianceReport{}, err
	}
	expiring, err := p.ExpiringClearanceJobsForAshAdvisory(ctx, ash_advisoryID, now.Add(48*time.Hour), 100)
	if err != nil {
		return domain.ComplianceReport{}, err
	}
	count, err := p.OpenAshIncidentCount(ctx, ash_advisoryID)
	if err != nil {
		return domain.ComplianceReport{}, err
	}
	return domain.ComplianceReport{AshAdvisoryID: ash_advisoryID, GeneratedAt: now.UTC(), Progress: progress, Expiring: expiring, OpenAshIncidents: count}, nil
}
