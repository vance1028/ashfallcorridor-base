package service

import (
	"context"
	"fmt"

	"ashfall-corridor-control/internal/domain"
	"ashfall-corridor-control/internal/repository"
)

func (s *Service) StartFlightWindow(ctx context.Context, meta RequestMeta, id string, version int64) error {
	return s.changeFlightWindow(ctx, meta, id, version, domain.FlightWindowRunning, "start")
}

func (s *Service) CompleteFlightWindow(ctx context.Context, meta RequestMeta, id string, version int64) error {
	return s.changeFlightWindow(ctx, meta, id, version, domain.FlightWindowCompleted, "complete")
}

func (s *Service) CancelFlightWindow(ctx context.Context, meta RequestMeta, id string, version int64) error {
	return s.changeFlightWindow(ctx, meta, id, version, domain.FlightWindowCancelled, "cancel")
}

func (s *Service) changeFlightWindow(ctx context.Context, meta RequestMeta, id string, version int64, next domain.FlightWindowStatus, action string) error {
	return s.repo.InTx(ctx, func(tx repository.Repository) error {
		repo, ok := tx.(interface {
			StartFlightWindow(context.Context, string, int64) error
			CompleteFlightWindow(context.Context, string, int64) error
			CancelFlightWindow(context.Context, string, int64) error
		})
		if !ok {
			return fmt.Errorf("flight_window repository unavailable")
		}
		var err error
		switch next {
		case domain.FlightWindowRunning:
			err = repo.StartFlightWindow(ctx, id, version)
		case domain.FlightWindowCompleted:
			err = repo.CompleteFlightWindow(ctx, id, version)
		case domain.FlightWindowCancelled:
			err = repo.CancelFlightWindow(ctx, id, version)
		}
		if err != nil {
			return err
		}
		return tx.WriteAudit(ctx, audit(meta, "flight_window", id, action, "success", nil))
	})
}
