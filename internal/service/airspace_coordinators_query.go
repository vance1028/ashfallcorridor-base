package service

import (
	"context"
	"fmt"

	"ashfall-corridor-control/internal/domain"
	"ashfall-corridor-control/internal/repository"
)

func (s *Service) ListAirspaceCoordinators(ctx context.Context, role domain.AirspaceCoordinatorRole, limit, offset int) ([]domain.AirspaceCoordinator, int, error) {
	repo, ok := s.repo.(interface {
		ListAirspaceCoordinators(context.Context, domain.AirspaceCoordinatorRole, int, int) ([]domain.AirspaceCoordinator, int, error)
	})
	if !ok {
		return nil, 0, fmt.Errorf("airspace_coordinator query repository unavailable")
	}
	items, total, err := repo.ListAirspaceCoordinators(ctx, role, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	return append([]domain.AirspaceCoordinator(nil), items...), total, nil
}

func (s *Service) RenameAirspaceCoordinator(ctx context.Context, meta RequestMeta, id, name string) error {
	if err := validateCode(name, "airspace_coordinator name"); err != nil {
		return err
	}
	return s.repo.InTx(ctx, func(tx repository.Repository) error {
		repo, ok := tx.(interface {
			RenameAirspaceCoordinator(context.Context, string, string) error
		})
		if !ok {
			return fmt.Errorf("airspace_coordinator mutation repository unavailable")
		}
		if err := repo.RenameAirspaceCoordinator(ctx, id, name); err != nil {
			return err
		}
		return tx.WriteAudit(ctx, audit(meta, "airspace_coordinator", id, "rename", "success", nil))
	})
}
