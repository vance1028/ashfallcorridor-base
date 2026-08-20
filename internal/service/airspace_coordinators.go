package service

import (
	"context"
	"fmt"

	"ashfall-corridor-control/internal/domain"
	"ashfall-corridor-control/internal/repository"
	"github.com/google/uuid"
)

func (s *Service) RegisterAirspaceCoordinator(ctx context.Context, meta RequestMeta, name string, role domain.AirspaceCoordinatorRole) (domain.AirspaceCoordinator, error) {
	airspace_coordinator := domain.AirspaceCoordinator{ID: uuid.NewString(), Name: name, Role: role}
	if err := airspace_coordinator.Validate(); err != nil {
		return domain.AirspaceCoordinator{}, err
	}
	err := s.repo.InTx(ctx, func(tx repository.Repository) error {
		repo, ok := tx.(interface {
			CreateAirspaceCoordinator(context.Context, domain.AirspaceCoordinator) error
		})
		if !ok {
			return fmt.Errorf("airspace_coordinator repository unavailable")
		}
		if err := repo.CreateAirspaceCoordinator(ctx, airspace_coordinator); err != nil {
			return fmt.Errorf("register airspace_coordinator: %w", err)
		}
		return tx.WriteAudit(ctx, audit(meta, "airspace_coordinator", airspace_coordinator.ID, "create", "success", nil))
	})
	if err != nil {
		return domain.AirspaceCoordinator{}, err
	}
	return airspace_coordinator, nil
}

func (s *Service) LoadAirspaceCoordinator(ctx context.Context, id string) (domain.AirspaceCoordinator, error) {
	if repo, ok := s.repo.(interface {
		GetAirspaceCoordinator(context.Context, string) (domain.AirspaceCoordinator, error)
	}); ok {
		return repo.GetAirspaceCoordinator(ctx, id)
	}
	return domain.AirspaceCoordinator{}, fmt.Errorf("airspace_coordinator repository unavailable")
}

var _ repository.Repository = (*repository.Postgres)(nil)
