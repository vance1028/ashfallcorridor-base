package service

import (
	"context"
	"fmt"

	"ashfall-corridor-control/internal/domain"
	"ashfall-corridor-control/internal/repository"
)

func (s *Service) ListAshAdvisories(ctx context.Context, filter repository.AshAdvisoryFilter) ([]domain.AshAdvisory, int, error) {
	repo, ok := s.repo.(interface {
		ListAshAdvisories(context.Context, repository.AshAdvisoryFilter) ([]domain.AshAdvisory, int, error)
	})
	if !ok {
		return nil, 0, fmt.Errorf("ash_advisory query repository unavailable")
	}
	items, total, err := repo.ListAshAdvisories(ctx, filter)
	if err != nil {
		return nil, 0, err
	}
	return append([]domain.AshAdvisory(nil), items...), total, nil
}

func (s *Service) ListAshAdvisoryVolcanicStations(ctx context.Context, ash_advisoryID string) ([]domain.VolcanicStation, error) {
	repo, ok := s.repo.(interface {
		ListAshAdvisoryVolcanicStations(context.Context, string) ([]domain.VolcanicStation, error)
	})
	if !ok {
		return nil, fmt.Errorf("volcanic_station query repository unavailable")
	}
	items, err := repo.ListAshAdvisoryVolcanicStations(ctx, ash_advisoryID)
	if err != nil {
		return nil, err
	}
	return append([]domain.VolcanicStation(nil), items...), nil
}
