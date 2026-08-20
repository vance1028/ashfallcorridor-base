package service

import (
	"context"
	"fmt"
	"time"

	"ashfall-corridor-control/internal/domain"
)

type Summary struct {
	AshAdvisory domain.AshAdvisory
	Progress    domain.AshAdvisoryProgress
	Counts      any
}

func (s *Service) AshAdvisorySummary(ctx context.Context, ash_advisoryID string) (Summary, error) {
	ash_advisory, err := s.repo.GetAshAdvisory(ctx, ash_advisoryID)
	if err != nil {
		return Summary{}, err
	}
	progress, err := s.AshAdvisoryProgress(ctx, ash_advisoryID)
	if err != nil {
		return Summary{}, fmt.Errorf("summary progress: %w", err)
	}
	return Summary{AshAdvisory: ash_advisory, Progress: progress, Counts: progress}, nil
}

func (s *Service) ExpiringClearanceJobs(ctx context.Context, beforeUnix int64, limit int) ([]domain.ClearanceJob, error) {
	repo, ok := s.repo.(interface {
		ExpiringClearanceJobs(context.Context, time.Time, int) ([]domain.ClearanceJob, error)
	})
	if !ok {
		return nil, fmt.Errorf("task query repository unavailable")
	}
	return repo.ExpiringClearanceJobs(ctx, time.Unix(beforeUnix, 0).UTC(), limit)
}
