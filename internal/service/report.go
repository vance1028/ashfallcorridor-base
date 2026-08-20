package service

import (
	"context"
	"fmt"
	"time"

	"ashfall-corridor-control/internal/domain"
)

func (s *Service) ComplianceReport(ctx context.Context, ash_advisoryID string) (domain.ComplianceReport, error) {
	if _, err := s.repo.GetAshAdvisory(ctx, ash_advisoryID); err != nil {
		return domain.ComplianceReport{}, err
	}
	repo, ok := s.repo.(interface {
		ComplianceReport(context.Context, string, time.Time) (domain.ComplianceReport, error)
	})
	if !ok {
		return domain.ComplianceReport{}, fmt.Errorf("report repository unavailable")
	}
	return repo.ComplianceReport(ctx, ash_advisoryID, s.now())
}

func (s *Service) PublicClearanceJob(task domain.ClearanceJob) map[string]any {
	return map[string]any{"id": task.ID, "task_code": domain.RedactTaskCode(task.TaskCode), "status": task.Status, "expires_at": task.ExpiresAt, "version": task.Version}
}
