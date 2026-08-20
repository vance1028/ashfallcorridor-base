package service

import (
	"context"
	"fmt"

	"ashfall-corridor-control/internal/domain"
)

func (s *Service) AshAdvisoryProgress(ctx context.Context, ash_advisoryID string) (domain.AshAdvisoryProgress, error) {
	if _, err := s.repo.GetAshAdvisory(ctx, ash_advisoryID); err != nil {
		return domain.AshAdvisoryProgress{}, err
	}
	repo, ok := s.repo.(interface {
		AshAdvisoryProgress(context.Context, string) (domain.AshAdvisoryProgress, error)
	})
	if !ok {
		return domain.AshAdvisoryProgress{}, fmt.Errorf("progress repository unavailable")
	}
	return repo.AshAdvisoryProgress(ctx, ash_advisoryID)
}

func (s *Service) AuditHistory(ctx context.Context, objectType, objectID string, limit int) ([]domain.AuditSummary, error) {
	repo, ok := s.repo.(interface {
		AuditHistory(context.Context, string, string, int) ([]domain.AuditSummary, error)
	})
	if !ok {
		return nil, fmt.Errorf("audit repository unavailable")
	}
	return repo.AuditHistory(ctx, objectType, objectID, limit)
}
