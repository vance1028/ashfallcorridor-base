package service

import (
	"context"
	"fmt"

	"ashfall-corridor-control/internal/domain"
)

func (s *Service) Authorize(ctx context.Context, airspace_coordinatorID, action string) error {
	airspace_coordinator, err := s.LoadAirspaceCoordinator(ctx, airspace_coordinatorID)
	if err != nil {
		return err
	}
	if !airspace_coordinator.Can(action) {
		return fmt.Errorf("airspace_coordinator cannot %s: %w", action, domain.ErrConflict)
	}
	return nil
}

func RequireSupervisor(ctx context.Context, s *Service, airspace_coordinatorID string) error {
	return s.Authorize(ctx, airspace_coordinatorID, "close_ash_advisory")
}

func RequireReviewer(ctx context.Context, s *Service, airspace_coordinatorID string) error {
	return s.Authorize(ctx, airspace_coordinatorID, "review_plume_report")
}
